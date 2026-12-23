<script lang="ts">
	import { page } from '@ternkit/tern';
	import { Button, Composer } from '@ternkit/tern/ui';

	// A screen whose content changes in place while its composer has the
	// keyboard, as an app that signs out does ({#if signedIn}): the
	// composer goes away with the keyboard, and the signed-out content,
	// without a navigation bar, fills the whole screen again. Sign out
	// (the bar's button) swaps it; ?after=N swaps by itself N seconds
	// after the composer took focus. Hide keyboard blurs what has focus
	// (document.activeElement.blur()), which closes the keyboard. Its search
	// field goes into the navigation bar, under the title, also after signing
	// in again from the screen without a bar.
	const after = Number(page.url.searchParams.get('after') ?? 0);
	let signedIn = $state(true);
	let text = $state('');
	let composer = $state<ReturnType<typeof Composer>>();
	let status = $state('');
	function hideKeyboard() {
		(document.activeElement as HTMLElement | null)?.blur();
		status = document.activeElement === document.body ? 'The composer let go of the keyboard.' : 'Something still has focus.';
	}
	$effect(() => {
		if (signedIn) composer?.focus();
	});
	$effect(() => {
		if (!after || !signedIn) return;
		const t = setTimeout(() => (signedIn = false), after * 1000);
		return () => clearTimeout(t);
	});
</script>

<svelte:head><title>{signedIn ? 'Team chat' : 'Signed out'}</title></svelte:head>

{#if signedIn}
	<div class="chat" data-native-tabs="hidden">
		<div class="actions" data-native-bar="">
			<button type="button" data-native-icon="keyboard.chevron.compact.down" onclick={hideKeyboard}>Hide keyboard</button>
			<button type="button" data-native-icon="rectangle.portrait.and.arrow.right" onclick={() => (signedIn = false)}>Sign out</button>
		</div>
		<input class="search" type="search" data-native-search placeholder="Search messages" aria-label="Search messages" />
		{#if status}<p class="status" role="status">{status}</p>{/if}
		<ol class="messages" aria-label="Messages">
			{#each ['Morning!', 'The deploy is out.', 'Signing out for today.'] as m (m)}
				<li>{m}</li>
			{/each}
		</ol>
		<div class="composer">
			<Composer bind:this={composer} bind:value={text} placeholder="Message" label="Message" />
		</div>
	</div>
{:else}
	<div class="out" data-native-tabs="hidden" data-native-navbar="hidden">
		<h1>Signed out</h1>
		<p>The chat and its keyboard are gone: this page fills the screen.</p>
		<div class="end">
			<Button onclick={() => (signedIn = true)}>Sign in again</Button>
		</div>
	</div>
{/if}

<style>
	.chat {
		position: fixed;
		inset: 0;
		display: flex;
		flex-direction: column;
		background: var(--tern-bg);
	}
	.actions {
		display: flex;
		justify-content: flex-end;
		gap: 0.5rem;
		padding: 0.5rem 1rem;
	}
	.search {
		margin: 0 1rem;
	}
	@media (display-mode: native) {
		.actions,
		.search {
			display: none;
		}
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
		align-self: flex-start;
		padding: 0.5rem 0.75rem;
		border-radius: calc(var(--tern-radius) + 0.5rem);
		background: var(--tern-surface);
		border: 1px solid var(--tern-border);
	}
	.status {
		margin: 0;
		padding: 0.25rem 1rem;
		font-size: 0.875rem;
		color: var(--tern-muted);
	}
	.composer {
		padding: 0.5rem 1rem;
		border-top: 1px solid var(--tern-border);
		background: var(--tern-surface);
	}
	.out {
		position: fixed;
		inset: 0;
		display: flex;
		flex-direction: column;
		padding: calc(env(safe-area-inset-top) + 1rem) 1rem 0.5rem;
		background: var(--tern-bg);
	}
	.out h1 {
		margin: 0 0 0.5rem;
	}
	.out p {
		margin: 0;
		color: var(--tern-muted);
	}
	.end {
		margin-top: auto;
		display: flex;
		flex-direction: column;
	}
</style>
