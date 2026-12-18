<script lang="ts">
	import { document, finish, navigator } from './welcome.svelte';
	import Button from './Button.svelte';

	let step = $state('welcome');
</script>

<!-- The root layout shows this instead of the page: the whole screen,
     without the tab bar. -->
<div class="onboarding" data-native-tabs="hidden">
	<h1>Welcome</h1>
	{#if step === 'welcome'}
		<p>{document.title}, step {navigator.step}</p>
		<Button onclick={() => (step = 'server')}>Get started</Button>
	{:else if step === 'server'}
		<p>Step two: the server</p>
		<Button onclick={finish}>Done</Button>
	{/if}
</div>

<style>
	.onboarding {
		padding: 2rem 1rem;
	}
</style>
