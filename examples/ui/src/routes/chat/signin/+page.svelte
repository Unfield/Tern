<script lang="ts">
	import { goto } from '@ternkit/tern';
	import { Button } from '@ternkit/tern/ui';

	// A sign-in page that the chat list replaces, as an app's first
	// screen after signing in: the list is then the first screen of its
	// stack, with a large title over its search field.
</script>

<svelte:head><title>Sign in</title></svelte:head>

<h1>Sign in</h1>
<p>Signed out. The chat list replaces this page.</p>
<Button onclick={() => goto('/chat/list?large', { replaceState: true })}>Sign in</Button>
