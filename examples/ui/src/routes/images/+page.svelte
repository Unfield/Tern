<script lang="ts">
	import { onMount } from 'svelte';

	// Images from bytes: a Blob's object URL (in the app a data: URL), next
	// to the same PNG from its URL; and images without a size, which take
	// their picture's (docs/native/layout.md).

	// A 24 by 24 PNG, written out: bytes from 0 to 255.
	const tiny = new Uint8Array([
		137, 80, 78, 71, 13, 10, 26, 10, 0, 0, 0, 13, 73, 72, 68, 82, 0, 0, 0, 24, 0, 0, 0, 24, 8, 2, 0, 0, 0, 111, 21, 170, 175, 0, 0, 0, 93, 73, 68, 65, 84, 120, 218, 237, 210, 177, 13, 0, 33,
		12, 4, 65, 119, 224, 78, 47, 164, 70, 202, 161, 4, 244, 18, 178, 76, 194, 58, 252, 192, 210, 69, 14, 38, 128, 53, 31, 138, 173, 180, 251, 62, 99, 158, 150, 239, 86, 80, 132, 138, 7,
		244, 84, 132, 202, 129, 72, 17, 42, 31, 84, 80, 132, 202, 5, 61, 95, 29, 148, 21, 16, 253, 29, 40, 7, 42, 20, 48, 177, 0, 235, 142, 186, 163, 238, 168, 59, 250, 73, 71, 27, 232, 52,
		133, 78, 18, 32, 244, 54, 0, 0, 0, 0, 73, 69, 78, 68, 174, 66, 96, 130
	]);

	type Shown = { name: string; url: string; size: number; state: string };
	let blobs = $state<Shown[]>([]);

	function blobURL(bytes: Uint8Array<ArrayBuffer>): string {
		return URL.createObjectURL(new Blob([bytes], { type: 'image/png' }));
	}

	onMount(() => {
		blobs = [{ name: 'Tiny', url: blobURL(tiny), size: tiny.length, state: 'loading' }];
		for (const name of ['avatar', 'gradient']) {
			fetch(`/${name}.png`)
				.then((r) => r.arrayBuffer())
				.then((b) => {
					const bytes = new Uint8Array(b);
					blobs.push({ name: name[0]!.toUpperCase() + name.slice(1), url: blobURL(bytes), size: bytes.length, state: 'loading' });
				})
				.catch((e) => blobs.push({ name, url: '', size: 0, state: `fetch failed: ${(e as Error).message}` }));
		}
	});

	// The same, set as the src property (img.src = …), from res.blob() and
	// read with a FileReader.
	let byProperty = $state<HTMLImageElement>();
	let propertyState = $state('loading');
	let fromResponse = $state('');
	let fromReader = $state('');
	onMount(() => {
		fetch('/gradient.png')
			.then((r) => r.blob())
			.then((b) => {
				fromResponse = URL.createObjectURL(b);
				byProperty!.src = URL.createObjectURL(b);
				const reader = new FileReader();
				reader.onload = () => (fromReader = String(reader.result));
				reader.readAsDataURL(b);
			});
	});

	let figure = $state('loading');
	let tall = $state('loading');
</script>

<svelte:head><title>Images · Tern UI</title></svelte:head>

<h1>Images</h1>
<p class="lead">PNGs from a <code>Blob</code> (<code>URL.createObjectURL</code>), the same PNGs from their URL, and images without a size.</p>

<h2>From a Blob</h2>
<div class="row">
	{#each blobs as b (b.name)}
		<div class="cell">
			<img
				src={b.url}
				alt="{b.name} from a Blob"
				class="square"
				onload={() => (b.state = 'loaded')}
				onerror={() => (b.state = 'failed')}
			/>
			<span>{b.name} blob {b.state}, {b.size} bytes</span>
		</div>
	{/each}
</div>

<div class="row">
	<div class="cell">
		<img bind:this={byProperty} alt="Gradient set as src" class="square" onload={() => (propertyState = 'loaded')} />
		<span>img.src = … {propertyState}</span>
	</div>
	<div class="cell">
		{#if fromResponse}<img src={fromResponse} alt="Gradient from res.blob()" class="square" />{/if}
		<span>res.blob()</span>
	</div>
	<div class="cell">
		{#if fromReader}<img src={fromReader} alt="Gradient from a FileReader" class="square" />{/if}
		<span>readAsDataURL</span>
	</div>
</div>

<h2>From a URL</h2>
<div class="row">
	<div class="cell"><img src="/avatar.png" alt="Avatar from a URL" class="square" /><span>Avatar</span></div>
	<div class="cell"><img src="/gradient.png" alt="Gradient from a URL" class="square" /><span>Gradient</span></div>
</div>

<h2>Without a size</h2>
<p>With <code>width</code> and <code>height</code> attributes: their ratio until the picture loads, then the picture's.</p>
<figure class="fill">
	<img src="/gradient.png" alt="Gradient with a size" width="320" height="160" />
</figure>
<p>In a figure 120 pixels tall, with <code>object-fit: contain</code>.</p>
<figure class="fill contain">
	<img src="/gradient.png" alt="Contained gradient" />
</figure>
<p>A flex <code>&lt;figure&gt;</code> with an image at <code>width: 100%; height: 100%</code>: as tall as the picture.</p>
<figure class="fill" data-testid="unsized">
	<img src="/avatar.png" alt="Unsized avatar" onload={() => (figure = 'loaded')} />
</figure>
<p>Unsized image {figure}</p>
<p>A tall picture (276 by 1200) in a figure 17rem wide with <code>aspect-ratio</code> and <code>max-height: 20rem</code>: the figure is 20rem tall, and the picture, contained, is about 4.6rem wide in it, the figure a flex container.</p>
<figure class="tall" data-testid="tall">
	<img src="/tall.png" alt="A tall gradient" onload={() => (tall = 'loaded')} />
</figure>
<p>Tall image {tall}</p>

<style>
	.lead {
		color: var(--tern-muted);
	}
	.row {
		display: flex;
		flex-wrap: wrap;
		gap: 16px;
	}
	.cell {
		display: flex;
		flex-direction: column;
		gap: 4px;
		font-size: 13px;
	}
	.square {
		width: 96px;
		height: 96px;
		background: var(--tern-surface-2, #eee);
	}
	.fill {
		display: flex;
		margin: 0;
		max-width: 240px;
		border: 1px solid var(--tern-border, #ccc);
	}
	.fill img {
		width: 100%;
		height: 100%;
	}
	.contain {
		height: 120px;
	}
	.tall {
		display: flex;
		width: 17rem;
		max-height: 20rem;
		aspect-ratio: 276 / 1200;
		margin: 0;
		border: 1px solid var(--tern-border, #ccc);
		box-sizing: content-box;
	}
	.tall img {
		width: 100%;
		height: auto;
		max-height: 20rem;
		object-fit: contain;
		display: block;
	}
	.contain img {
		object-fit: contain;
		background: var(--tern-surface-2, #eee);
	}
</style>
