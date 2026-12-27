<script lang="ts">
	import { page } from '@ternkit/tern';
	import { Alert, Button, Composer, EmojiPicker } from '@ternkit/tern/ui';

	// A chat room as a chat app shows it: the messages fill the screen and
	// the composer sits at the bottom, right on top of the keyboard while
	// it is open. In the app the header's actions (video, call, the menu)
	// go into the navigation bar, and the header itself isn't drawn:
	// ?bar=hidden draws the header instead of the navigation bar,
	// ?bar=inline keeps the bar with a small title, ?header draws the
	// header under the bar too; ?tabs keeps the tab bar; ?focus opens
	// the keyboard; ?flow lays the room out in the page's flow, a column
	// as tall as the viewport, instead of fixed.
	const bar = page.url.searchParams.get('bar') ?? '';
	const tabs = page.url.searchParams.has('tabs');
	const flow = page.url.searchParams.has('flow');
	const own = bar === 'hidden' || page.url.searchParams.has('header');
	let status = $state('');
	let composer = $state<ReturnType<typeof Composer>>();
	$effect(() => {
		if (page.url.searchParams.has('focus')) composer?.focus();
	});
	let text = $state('');
	let picked = $state('');
	let noticeTaps = $state(0);
	let pinned = $state(false);
	let notify = $state('All');
	let messages = $state([
		{ id: 0, text: 'Message 1', own: false },
		// A long link wraps inside its bubble (overflow-wrap: anywhere).
		{ id: 1, text: 'https://grafana.example.com/d/checkout-latency/checkout-p99-by-region?orgId=1&from=now-24h', own: true },
		// So does a long word without hyphens.
		{ id: 2, text: 'Donaudampfschifffahrtsgesellschaftskapitänsmützenabzeichenherstellungsunternehmensverwaltungsgebäude – nur damit wir sehen …', own: false },
		...Array.from({ length: 22 }, (_, i) => ({ id: i + 3, text: `Message ${i + 2}`, own: i % 3 === 2 }))
	]);

	function send(t: string) {
		if (!t.trim()) return;
		messages = [...messages, { id: messages.length, text: t.trim(), own: true }];
	}
</script>

<svelte:head><title>Room</title></svelte:head>

<div class={['room', { flow }]} data-native-tabs={tabs ? undefined : 'hidden'} data-native-navbar={bar || undefined}>
	<header class={{ own }}>
		<a href="/chat" class="back" aria-label="Back">‹</a>
		<strong>Room</strong>
		<div class="actions" data-native-bar={bar === 'hidden' ? undefined : ''}>
			<button type="button" aria-label="Video call" data-native-icon="video" onclick={() => (status = 'Video call')}>Video</button>
			<button type="button" aria-label="Call" data-native-icon="phone" onclick={() => (status = 'Call')}>Call</button>
		</div>
		<div class="more" data-native-bar={bar === 'hidden' ? undefined : 'menu'} data-native-icon="ellipsis.circle">
			<button type="button" data-native-icon="magnifyingglass" onclick={() => (status = 'Search')}>Search</button>
			<button type="button" role="menuitemcheckbox" aria-checked={pinned} data-native-icon="pin" onclick={() => { pinned = !pinned; status = pinned ? 'Pinned' : 'Unpinned'; }}>Pin</button>
			<div role="menu" aria-label="Notifications" data-native-icon="bell">
				{#each ['All', 'Mentions', 'Muted'] as n (n)}
					<button type="button" role="menuitemradio" aria-checked={notify === n} onclick={() => { notify = n; status = `Notifications: ${n}`; }}>{n}</button>
				{/each}
			</div>
			<hr />
			<button type="button" data-native-role="destructive" data-native-icon="rectangle.portrait.and.arrow.right" onclick={() => (status = 'Left the room')}>Leave room</button>
		</div>
	</header>
	{#if status}<p class="status" role="status">{status}</p>{/if}
	<!-- A box that listens to click with a button inside: a tap on the
	     button reaches the button, then bubbles up to the box. -->
	<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
	<div class="notice" onclick={() => (noticeTaps += 1)}>
		<Alert tone="danger" title="No preview">
			Invalid URL: http://127.0.0.1:8448http://127.0.0.1:8448/_matrix/media/v3/preview_url
			{#snippet action()}
				<Button size="sm" variant="secondary" onclick={() => (status = 'Retrying')}>Retry</Button>
			{/snippet}
		</Alert>
	</div>
	{#if noticeTaps}<p class="status">Notice tapped {noticeTaps}×</p>{/if}
	<ol class="messages" aria-label="Messages">
		{#each messages as m (m.id)}
			<li class={{ own: m.own }}><span>{m.text}</span><time>21:{String(m.id + 10).padStart(2, '0')}</time></li>
		{/each}
	</ol>
	<!-- Tern UI's composer: a one-line text area that grows, and the
	     paperclip, an invisible file input over a button, whose menu opens
	     from the paperclip. -->
	<div class="composer">
		<Composer bind:this={composer} bind:value={text} emoji={EmojiPicker} onsend={send} onattach={(fs) => ((picked = fs[0]?.name ?? ''), false)} placeholder="Message" label="Message" />
	</div>
	{#if picked}<p class="picked">{picked}</p>{/if}
	<!-- A veil over the whole room that lets taps through. -->
	<div class="veil" aria-hidden="true"></div>
</div>

<style>
	.room {
		position: fixed;
		inset: 0;
		display: flex;
		flex-direction: column;
		background: var(--tern-bg);
	}
	.room.flow {
		position: static;
		height: 100dvh;
	}
	header {
		display: flex;
		align-items: center;
		gap: 0.75rem;
		padding: calc(env(safe-area-inset-top) + 0.5rem) 1rem 0.5rem;
		border-bottom: 1px solid var(--tern-border);
		background: var(--tern-surface);
	}
	header strong {
		flex: 1;
	}
	/* In the app the navigation bar has the title and the actions. */
	@media (display-mode: native) {
		header:not(.own) {
			display: none;
		}
	}
	.actions,
	.more {
		display: flex;
		gap: 0.5rem;
		font-size: 0.875rem;
	}
	.more [role='menu'] {
		display: contents;
	}
	.more hr {
		display: none;
	}
	.more [aria-checked='true'] {
		font-weight: 600;
	}
	.status {
		margin: 0;
		padding: 0.25rem 1rem;
		font-size: 0.875rem;
		color: var(--tern-muted);
	}
	.back {
		font-size: 1.75rem;
		line-height: 1;
		color: var(--tern-fg);
		text-decoration: none;
	}
	.messages {
		flex: 1;
		min-height: 0;
		overflow-y: auto;
		margin: 0;
		padding: 0.75rem 1rem;
		list-style: none;
		display: flex;
		flex-direction: column;
		gap: 0.5rem;
	}
	.messages li {
		display: flex;
		align-items: baseline;
		gap: 0.5rem;
		max-width: 85%;
		overflow-wrap: anywhere;
		align-self: flex-start;
		padding: 0.5rem 0.75rem;
		/* calc() with var() in border-radius, as Tern UI's cards use. */
		border-radius: calc(var(--tern-radius) + 0.5rem);
		background: var(--tern-surface);
		border: 1px solid var(--tern-border);
	}
	.notice {
		padding: 0.5rem 1rem 0;
	}
	.veil {
		position: fixed;
		inset: 0;
		pointer-events: none;
	}
	.messages li.own {
		align-self: flex-end;
		color: var(--tern-accent-fg);
		background: var(--tern-accent);
		border-color: transparent;
	}
	.messages time {
		/* The text gives way to a long link; the time stays whole. */
		flex: none;
		font-size: 0.75rem;
		opacity: 0.7;
	}
	.composer {
		padding: 0.5rem 1rem;
		border-top: 1px solid var(--tern-border);
		background: var(--tern-surface);
	}
	.picked {
		margin: 0;
		padding: 0 1rem 0.5rem;
		background: var(--tern-surface);
	}
</style>
