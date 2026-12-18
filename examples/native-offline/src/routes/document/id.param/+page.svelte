<script lang="ts">
	import { page } from '@ternkit/tern';

	// /document/1 runs under a transparent bar, /document/2 without one;
	// both hide the tab bar. The screen is at least as tall as the page's
	// visible area (min-height: 100vh), and no taller, so it doesn't scroll.
	const bare = $derived(page.params.id === '2');
</script>

<svelte:head>
	<title>Document {page.params.id}</title>
</svelte:head>

<div class="screen" data-native-navbar={bare ? 'hidden' : 'transparent'} data-native-tabs="hidden">
	<div class="cover">
		<p class="kicker">Document {page.params.id}</p>
		<h1>{bare ? 'No bar' : 'Transparent bar'}</h1>
	</div>
	<div class="body">
		<!-- .body grows in the min-height: 100vh column; .welcome centers its content in it. -->
		<section class="welcome">
			<p>Centered in the space below the cover.</p>
			<a href={bare ? '/document/1' : '/document/2'}>{bare ? 'With a transparent bar' : 'Without a bar'}</a>
		</section>
	</div>
	<footer>The bottom of 100vh</footer>
</div>

<style>
	.screen {
		display: flex;
		flex-direction: column;
	}
	footer {
		padding: 12px 16px;
		background: #ece9ff;
		color: #2c2550;
		text-align: center;
	}
	@media (display-mode: native) {
		.screen {
			/* Over main's margins and padding: the whole screen. */
			margin: -1rem -1rem -1rem;
			min-height: 100vh;
		}
		.cover {
			/* env() inside calc() with a fallback, in height. */
			height: calc(env(safe-area-inset-top, 0px) + 120px);
			box-sizing: border-box;
			padding: calc(env(safe-area-inset-top, 0px) + 8px) 16px 0;
			background: linear-gradient(180deg, #1b1830, #2c2550);
			color: white;
		}
		.kicker {
			margin: 0;
			color: #d8d3ff;
		}
		h1 {
			margin: 4px 0 0;
		}
		.body {
			flex: 1;
			display: flex;
			flex-direction: column;
		}
		.welcome {
			display: flex;
			flex-direction: column;
			justify-content: center;
			align-items: center;
			flex: 1;
			background: #faf9ff;
		}
	}
	a {
		color: #3a4ce0;
	}
</style>
