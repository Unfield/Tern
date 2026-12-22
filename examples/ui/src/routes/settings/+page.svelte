<script lang="ts">
	import { deviceInfo } from '@ternkit/tern/device';
	import { Avatar, ListGroup, ListRow, toast } from '@ternkit/tern/ui';

	// A settings screen as iOS Settings draws it: inset groups of rows on
	// the system's grouped background. ListRow is a link, a button, a
	// switch, a field or plain text, by its props.
	let notifications = $state(true);
	let sounds = $state(false);
	let previews = $state(true);
	let name = $state('Ada Lovelace');
	let email = $state('');
	let status = $state('');
	let signedOut = $state(false);
	const device = deviceInfo();

	// The page's background: the screen's <body> natively (each screen has
	// its own), the document's in a browser.
	function grouped(el: HTMLElement) {
		const body = el.closest('body');
		if (!body) return;
		// The style attribute: Tern Native lays out from attributes and
		// stylesheets, not from the style object.
		const was = body.getAttribute('style');
		body.setAttribute('style', 'background: var(--tern-grouped-bg)');
		return {
			destroy() {
				if (was === null) body.removeAttribute('style');
				else body.setAttribute('style', was);
			}
		};
	}
</script>

<svelte:head><title>Settings · Tern UI</title></svelte:head>

<div class="settings" use:grouped>
	<h1>Settings</h1>

	<ListGroup>
		<ListRow label={name || 'Your name'} description="Account, devices and sign-in" href="/account">
			{#snippet leading()}<Avatar name={name || 'You'} src="/avatar.png" size="3.75rem" />{/snippet}
		</ListRow>
	</ListGroup>

	<ListGroup header="Notifications" footer="Previews show a message's text on the lock screen.">
		<ListRow label="Allow notifications" bind:checked={notifications} iconColor="#ff3b30">
			{#snippet icon()}<svg viewBox="0 0 16 16" fill="currentColor"><path d="M8 1.5a4.5 4.5 0 0 0-4.5 4.5v2.6L2.2 11h11.6l-1.3-2.4V6A4.5 4.5 0 0 0 8 1.5ZM6.2 12.5a1.8 1.8 0 0 0 3.6 0Z" /></svg>{/snippet}
		</ListRow>
		<ListRow label="Sounds" bind:checked={sounds} disabled={!notifications} iconColor="#ff2d55">
			{#snippet icon()}<svg viewBox="0 0 16 16" fill="currentColor"><path d="M2 6h2.5L8 3v10L4.5 10H2Z" /><path d="M10.5 5.5a3.5 3.5 0 0 1 0 5M12.5 3.5a6.3 6.3 0 0 1 0 9" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round" /></svg>{/snippet}
		</ListRow>
		<ListRow label="Show previews" bind:checked={previews} iconColor="#5856d6">
			{#snippet icon()}<svg viewBox="0 0 16 16" fill="currentColor"><path d="M8 3.5C4.5 3.5 2 8 2 8s2.5 4.5 6 4.5S14 8 14 8s-2.5-4.5-6-4.5Zm0 2a2.5 2.5 0 1 1 0 5 2.5 2.5 0 0 1 0-5Z" /></svg>{/snippet}
		</ListRow>
		<ListRow label="Language" value="English" href="/rtl" iconColor="#007aff">
			{#snippet icon()}<svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.3"><circle cx="8" cy="8" r="6" /><path d="M2 8h12M8 2c2 2 2 10 0 12M8 2c-2 2-2 10 0 12" /></svg>{/snippet}
		</ListRow>
	</ListGroup>

	<ListGroup header="Profile" footer="Shown to the people you chat with.">
		<ListRow label="Name" bind:text={name} placeholder="Your name" autocomplete="name" />
		<ListRow label="Email" bind:text={email} type="email" inputmode="email" placeholder="you@example.com" autocomplete="email" />
		<ListRow label="Status" bind:text={status} />
	</ListGroup>

	<ListGroup header="About this device">
		<ListRow label="Model" value={device.model || 'Unknown'} />
		<ListRow label="System" value={[device.systemName, device.systemVersion].filter(Boolean).join(' ') || 'Unknown'} />
		<ListRow label="Platform" value={device.platform} />
	</ListGroup>

	<ListGroup>
		<ListRow label="Help" onclick={() => toast('Help is on its way')} />
		<ListRow label="Export data" description="Available once your account is verified" onclick={() => {}} disabled />
		<ListRow label="Sign out" destructive onclick={() => (signedOut = true)} />
	</ListGroup>
	{#if signedOut}<p class="status" role="status">Signed out</p>{/if}
</div>

<style>
	.settings {
		max-width: 40rem;
		margin: 0 auto;
	}
	h1 {
		margin: 0 0 1.25rem;
	}
	/* In the app the navigation bar shows the title. */
	@media (display-mode: native) {
		h1 {
			display: none;
		}
		.settings {
			padding-top: 0.75rem;
		}
	}
	.status {
		margin: 0;
		padding: 0 1rem;
		color: var(--tern-grouped-muted);
	}
</style>
