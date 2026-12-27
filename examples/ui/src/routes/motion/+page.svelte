<script lang="ts">
	import { Button } from '@ternkit/tern/ui';
	import { blur, fade, fly, scale, slide } from 'svelte/transition';
	import { flip } from 'svelte/animate';

	// Transitions: each box comes and goes with its own.
	let shown = $state(true);
	// A list whose rows come, go and move.
	let next = 4;
	let rows = $state([1, 2, 3]);
	const add = () => (rows = [next++, ...rows]);
	const remove = (n: number) => (rows = rows.filter((r) => r !== n));
	const shuffle = () => (rows = [...rows].reverse());
	// CSS transitions: a class turns the card.
	let on = $state(false);
</script>

<svelte:head><title>Look and motion · Tern UI</title></svelte:head>

<h1>Look and motion</h1>
<p class="lead">Gradients, shadows, outlines and transforms; SVG text, symbols and gradients; Svelte's transitions, CSS transitions, fonts and sticky headers.</p>

<section aria-labelledby="boxes">
	<h2 id="boxes">Boxes</h2>
	<div class="boxes">
		<div class="box linear" data-testid="linear">Linear</div>
		<div class="box radial">Radial</div>
		<div class="box shadows">Shadows</div>
		<div class="box outlined">Outline</div>
		<div class="box turned">Rotate</div>
		<div class="box scaled">Scale</div>
	</div>
	<div class="wide" data-testid="ratio">aspect-ratio: 16 / 9</div>
</section>

<section aria-labelledby="transitions">
	<h2 id="transitions">Transitions</h2>
	<Button onclick={() => (shown = !shown)} data-testid="toggle">{shown ? 'Hide' : 'Show'}</Button>
	<div class="boxes stage">
		{#if shown}
			<div class="box chip" transition:fade={{ duration: 600 }}>fade</div>
			<div class="box chip" in:fly={{ y: 40, duration: 800 }} out:fade={{ duration: 400 }}>fly</div>
			<div class="box chip" transition:scale={{ start: 0.3, duration: 700 }}>scale</div>
			<div class="box chip" transition:blur={{ duration: 600 }}>blur</div>
		{/if}
	</div>
	{#if shown}
		<div class="panel" transition:slide={{ duration: 700 }}>A panel that slides open and closed, and what is below it moves along.</div>
	{/if}
	<p class="after">Below the panel.</p>
</section>

<section aria-labelledby="list">
	<h2 id="list">A list</h2>
	<div class="actions">
		<Button onclick={add} data-testid="add">Add</Button>
		<Button variant="secondary" onclick={shuffle} data-testid="reverse">Reverse</Button>
	</div>
	<ul class="rows">
		{#each rows as r (r)}
			<li animate:flip={{ duration: 400 }} in:fly={{ x: -60, duration: 400 }} out:slide={{ duration: 400 }}>
				<span>Row {r}</span>
				<Button variant="ghost" size="sm" onclick={() => remove(r)}>Remove</Button>
			</li>
		{/each}
	</ul>
</section>

<section aria-labelledby="svg">
	<h2 id="svg">SVG</h2>
	<svg class="sprite" aria-hidden="true">
		<defs>
			<symbol id="icon-star" viewBox="0 0 24 24">
				<path d="M12 2l3 6.5 7 .8-5.2 4.8 1.4 7L12 17.6 5.8 21l1.4-7L2 9.3l7-.8z" fill="currentColor" />
			</symbol>
			<symbol id="icon-heart" viewBox="0 0 24 24">
				<path d="M12 21s-7.5-4.6-9.5-9.2C1 8 3.5 4 7.4 4c2 0 3.6 1.2 4.6 2.7C13 5.2 14.6 4 16.6 4 20.5 4 23 8 21.5 11.8 19.5 16.4 12 21 12 21z" fill="currentColor" />
			</symbol>
		</defs>
	</svg>
	<div class="icons">
		<svg width="32" height="32" class="star"><use href="#icon-star" /></svg>
		<svg width="32" height="32" class="heart"><use href="#icon-heart" /></svg>
		<svg width="48" height="48" class="star"><use href="#icon-star" /></svg>
	</div>
	<svg class="chart" viewBox="0 0 300 160" role="img" aria-label="Sales by month">
		<defs>
			<linearGradient id="bar" x1="0" y1="0" x2="0" y2="1">
				<stop offset="0" stop-color="#6366f1" />
				<stop offset="1" stop-color="#22d3ee" />
			</linearGradient>
		</defs>
		<text x="150" y="16" text-anchor="middle" font-size="13" font-weight="600" fill="currentColor">Sales by month</text>
		<text x="12" y="85" text-anchor="middle" font-size="10" fill="currentColor" transform="rotate(-90 12 85)">Units</text>
		{#each [40, 72, 55, 96, 80] as v, i (i)}
			<rect x={40 + i * 50} y={136 - v} width="32" height={v} rx="4" fill="url(#bar)" />
			<text x={56 + i * 50} y="150" text-anchor="middle" font-size="10" fill="currentColor">{['Jan', 'Feb', 'Mar', 'Apr', 'May'][i]}</text>
			<text x={56 + i * 50} y={131 - v} text-anchor="middle" font-size="9" fill="currentColor">{v}</text>
		{/each}
	</svg>
</section>

<section aria-labelledby="fonts">
	<h2 id="fonts">Fonts</h2>
	<p class="caps">Go Smallcaps, bundled from static/fonts with @font-face.</p>
</section>

<section aria-labelledby="sticky">
	<h2 id="sticky">Sticky headers</h2>
	<div class="contacts" data-testid="contacts">
		{#each ['A', 'B', 'C'] as letter (letter)}
			<div class="group">
				<h3 class="letter">{letter}</h3>
				{#each [1, 2, 3, 4, 5, 6] as n (n)}
					<p class="contact">{letter} contact {n}</p>
				{/each}
			</div>
		{/each}
	</div>
</section>

<section aria-labelledby="css">
	<h2 id="css">CSS transitions</h2>
	<Button onclick={() => (on = !on)} data-testid="turn">Turn</Button>
	<div class={['card', { on }]} data-testid="card">transition: transform, opacity, background-color</div>
</section>

<style>
	.sprite {
		position: absolute;
		width: 0;
		height: 0;
		overflow: hidden;
	}
	.icons {
		display: flex;
		gap: 1rem;
		align-items: center;
	}
	.star {
		color: #f59e0b;
	}
	.heart {
		color: #e11d48;
	}
	.chart {
		display: block;
		width: 100%;
		height: auto;
		margin-block-start: 1rem;
		color: var(--tern-fg);
	}
	@font-face {
		font-family: 'Go Smallcaps';
		src: url('/fonts/Go-Smallcaps.ttf') format('truetype');
	}
	.caps {
		font-family: 'Go Smallcaps', serif;
		font-size: 1.25rem;
	}
	.lead {
		color: var(--tern-muted);
	}
	section {
		margin-block: 1.5rem;
	}
	.boxes {
		display: flex;
		flex-wrap: wrap;
		gap: 1rem;
		margin-block: 1rem;
	}
	.box {
		display: grid;
		place-items: center;
		width: 6.5rem;
		height: 4.5rem;
		border-radius: 0.75rem;
		font-size: 0.875rem;
		font-weight: 600;
		background: var(--tern-surface);
		color: var(--tern-fg);
	}
	.linear {
		background: linear-gradient(135deg, #6366f1, #ec4899);
		color: white;
	}
	.radial {
		background: radial-gradient(circle at 30% 30%, #fde68a, #f97316 70%);
	}
	.shadows {
		box-shadow:
			0 1px 2px rgb(0 0 0 / 0.2),
			0 10px 24px -4px rgb(99 102 241 / 0.6);
	}
	.outlined {
		outline: 3px solid #10b981;
		outline-offset: 4px;
	}
	.turned {
		rotate: -8deg;
		background: #dbeafe;
		color: #1e3a8a;
	}
	.scaled {
		transform: scale(0.8);
		background: #dcfce7;
		color: #14532d;
	}
	.wide {
		display: grid;
		place-items: center;
		aspect-ratio: 16 / 9;
		max-width: 20rem;
		border-radius: 0.75rem;
		background: linear-gradient(to bottom, #0ea5e9, #1e3a8a);
		color: white;
		font-weight: 600;
	}
	.stage {
		min-height: 4.5rem;
	}
	.chip {
		background: #ede9fe;
		color: #4c1d95;
	}
	.panel {
		padding: 1rem;
		border-radius: 0.75rem;
		background: #fef3c7;
		color: #78350f;
	}
	.after {
		color: var(--tern-muted);
	}
	.actions {
		display: flex;
		gap: 0.5rem;
	}
	.rows {
		list-style: none;
		margin: 1rem 0 0;
		padding: 0;
	}
	.rows li {
		display: flex;
		align-items: center;
		justify-content: space-between;
		padding: 0.5rem 0.75rem;
		margin-block-end: 0.5rem;
		border-radius: 0.5rem;
		background: var(--tern-surface);
		border: 1px solid var(--tern-border);
	}
	.contacts {
		height: 15rem;
		overflow-y: auto;
		border: 1px solid var(--tern-border);
		border-radius: 0.75rem;
	}
	.letter {
		position: sticky;
		top: 0;
		margin: 0;
		padding: 0.25rem 0.75rem;
		font-size: 0.875rem;
		background: var(--tern-surface-2);
		border-bottom: 1px solid var(--tern-border);
	}
	.contact {
		margin: 0;
		padding: 0.5rem 0.75rem;
	}
	.card {
		margin-block-start: 1rem;
		padding: 1.5rem;
		border-radius: 0.75rem;
		background-color: #e0f2fe;
		color: #0c4a6e;
		transition:
			transform 0.6s ease,
			opacity 0.6s ease,
			background-color 0.6s ease;
	}
	.card.on {
		transform: rotate(6deg) scale(0.9);
		opacity: 0.6;
		background-color: #fecdd3;
	}
</style>
