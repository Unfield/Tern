<script lang="ts">
	import { tick, untrack, type Snippet } from 'svelte';
	import { tb } from '../runtime/i18n.svelte.js';
	import { bannerKey, bannerScript, focusAfterRemoving, focusMain } from './flows.js';

	type Props = {
		tone?: 'info' | 'success' | 'warning' | 'danger';
		title?: string;
		/** Shows a close button. With an id, a dismissed banner stays hidden on later visits. */
		dismissible?: boolean;
		/** Remembers the dismissal in localStorage under this name; change it to show a new notice. */
		id?: string;
		/** Called after the banner is dismissed. */
		ondismiss?: () => void;
		/** Announces the banner (role="status"), for one that appears in response to something. */
		announce?: boolean;
		/** A link or button for what to do about it. */
		action?: Snippet;
		children?: Snippet;
		class?: string;
	};
	let { tone = 'info', title, dismissible = false, id, ondismiss, announce = false, action, children, class: klass = '' }: Props = $props();

	const icons = {
		info: 'M8 7v4M8 5h.01',
		success: 'M5 8.5l2 2 4-4.5',
		warning: 'M8 5v3.5M8 11h.01',
		danger: 'M6 6l4 4M10 6l-4 4'
	};
	const remembered = untrack(() => dismissible && !!id);
	let dismissed = $state(false);

	// The server renders the banner; a script in <head> hides it before
	// paint when it was dismissed before, and this removes it after hydration.
	$effect(() => {
		if (!remembered || !id) return;
		try {
			if (localStorage.getItem(bannerKey(id))) dismissed = true;
		} catch {
			// Storage blocked: show it.
		}
	});

	let root = $state<HTMLElement>();

	async function dismiss() {
		const next = focusAfterRemoving(root);
		dismissed = true;
		if (remembered && id) {
			try {
				localStorage.setItem(bannerKey(id), '1');
			} catch {
				// Storage blocked: dismissed for this page only.
			}
		}
		ondismiss?.();
		await tick();
		if (next) (next.isConnected ? next : focusMain())?.focus();
	}
</script>

<svelte:head>
	{#if remembered && id}{@html bannerScript(id)}{/if}
</svelte:head>

{#if !dismissed}
	<div bind:this={root} class="tern-banner {tone} {klass}" data-tern-banner={remembered ? id : undefined} role={announce ? 'status' : undefined}>
		<div class="inner">
			<svg class="icon" viewBox="0 0 16 16" width="18" height="18" aria-hidden="true">
				<circle cx="8" cy="8" r="6.5" fill="none" stroke="currentColor" stroke-width="1.4" />
				<path d={icons[tone]} fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round" />
			</svg>
			<p class="text">
				{#if title}<strong class="title">{title}</strong>{/if}
				{#if children}<span class="body">{@render children()}</span>{/if}
			</p>
			{#if action}<div class="action">{@render action()}</div>{/if}
			{#if dismissible}
				<button type="button" class="close" aria-label={tb('tern.ui.banner.dismiss')} onclick={dismiss}>
					<svg viewBox="0 0 16 16" width="16" height="16" aria-hidden="true"><path d="M4.5 4.5l7 7m0-7l-7 7" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" /></svg>
				</button>
			{/if}
		</div>
	</div>
{/if}

<style>
	.tern-banner {
		container-type: inline-size;
		border-bottom: 1px solid;
		font-size: 0.875rem;
	}
	.inner {
		display: flex;
		align-items: center;
		gap: 0.5rem 0.75rem;
		padding: 0.6rem 1rem;
	}
	.icon {
		flex: none;
		align-self: flex-start;
		margin-top: 0.1rem;
	}
	.text {
		flex: 1;
		min-width: 0;
		margin: 0;
	}
	.title {
		font-weight: 650;
		margin-inline-end: 0.4rem;
	}
	.body {
		color: var(--tern-fg);
	}
	.body :global(a) {
		color: inherit;
		font-weight: 550;
		text-underline-offset: 0.2em;
	}
	.action {
		display: flex;
		flex: none;
		gap: 0.5rem;
	}
	.action :global(form) {
		display: contents;
	}
	.close {
		flex: none;
		display: grid;
		place-items: center;
		width: 1.75rem;
		height: 1.75rem;
		margin: -0.2rem -0.35rem -0.2rem 0;
		padding: 0;
		color: inherit;
		background: transparent;
		border: 0;
		border-radius: var(--tern-radius-sm);
		cursor: pointer;
	}
	.close:hover {
		background: color-mix(in oklch, currentColor 12%, transparent);
	}
	.close:focus-visible,
	.body :global(a:focus-visible) {
		outline: 2px solid var(--tern-ring);
		outline-offset: 1px;
	}
	/* On a phone the action goes under the text. */
	@container (max-width: 34rem) {
		.inner {
			flex-wrap: wrap;
		}
		.text {
			flex-basis: calc(100% - 18px - 0.75rem - 1.75rem - 0.75rem);
		}
		.action {
			order: 3;
			flex-basis: 100%;
			box-sizing: border-box;
			padding-left: calc(18px + 0.75rem);
		}
	}
	.info {
		background: var(--tern-accent-soft);
		border-color: color-mix(in oklch, var(--tern-accent) 30%, transparent);
		color: var(--tern-accent);
	}
	.success {
		background: var(--tern-success-soft);
		border-color: color-mix(in oklch, var(--tern-success) 30%, transparent);
		color: color-mix(in oklch, var(--tern-success) 80%, var(--tern-fg));
	}
	.warning {
		background: var(--tern-warning-soft);
		border-color: color-mix(in oklch, var(--tern-warning) 35%, transparent);
		color: color-mix(in oklch, var(--tern-warning) 55%, var(--tern-fg));
	}
	.danger {
		background: var(--tern-danger-soft);
		border-color: color-mix(in oklch, var(--tern-danger) 30%, transparent);
		color: color-mix(in oklch, var(--tern-danger) 85%, var(--tern-fg));
	}
</style>
