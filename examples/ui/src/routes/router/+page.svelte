<script lang="ts">
	import { goto, onNavigate, page } from '@ternkit/tern';
	import { onMount } from 'svelte';
	import Rooms from './Rooms.svelte';

	// Navigation edge cases for the router's end-to-end tests: more than one
	// goto() to the same place from a single click.
	const step = $derived(Number(page.url.searchParams.get('step') ?? '1'));
	const next = $derived(`/router?step=${step + 1}`);

	// As apps do for view transitions: hold the old page until the new one is in.
	onNavigate((nav) => {
		if (!page.url.searchParams.has('vt') || !document.startViewTransition) return;
		return new Promise<void>((resolve) => {
			document.startViewTransition(async () => {
				resolve();
				await nav.complete;
			});
		});
	});

	onMount(() => {
		// A capturing listener that navigates before the link's own handler.
		const capture = (e: MouseEvent) => {
			const a = (e.target as Element).closest('a[data-twice]');
			if (a) void goto(a.getAttribute('href')!);
		};
		document.addEventListener('click', capture, true);
		return () => document.removeEventListener('click', capture, true);
	});
</script>

<svelte:head><title>Router · Tern UI</title></svelte:head>

<h1>Router</h1>
<p data-testid="step">Step {step}</p>
<a href={next} data-twice onclick={() => void goto(next)}>Next, navigated twice</a>
<button
	type="button"
	onclick={() => {
		void goto(next);
		void goto(next);
	}}>Next, with two gotos</button
>
<button
	type="button"
	onclick={() => {
		void goto('#end');
		void goto('#end');
	}}>To the end, with two gotos</button
>
<p id="end">End</p>
<Rooms />
