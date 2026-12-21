<script lang="ts">
	import type { Snippet } from 'svelte';
	import { tb } from '../runtime/i18n.svelte.js';
	import { encodeQR, qrPath, type QRLevel } from './qr.js';

	type Props = {
		/** What the code holds, such as an invite link. */
		value: string;
		/** The accessible name, such as "QR code for joining Acme". */
		label: string;
		/** Width and height in pixels, quiet zone included. Default: 192. */
		size?: number;
		/**
		 * Error correction: L, M, Q or H (about 7, 15, 25 or 30 % of the
		 * code can be damaged). Default: M; H with a logo.
		 */
		level?: QRLevel;
		/** The dark modules' color. Default: black. */
		color?: string;
		/** The background and quiet zone. Default: white, in dark mode too. */
		background?: string;
		/** The light margin around the code, in modules. Default: 4, as the standard asks. */
		quietZone?: number;
		/** A small mark in the middle, such as the app's icon; it raises the level to H. */
		logo?: Snippet;
		class?: string;
	};
	let { value, label, size = 192, level, color = '#000', background = '#fff', quietZone = 4, logo, class: klass = '' }: Props = $props();

	const code = $derived.by(() => {
		try {
			return encodeQR(value, { level: logo ? 'H' : (level ?? 'M') });
		} catch {
			return null;
		}
	});
	const zone = $derived(Math.max(0, Math.floor(quietZone)));
	const box = $derived(code ? code.size + zone * 2 : 0);
</script>

<!--
	A QR code, drawn as one SVG path in the browser and as native shapes in
	Tern Native. It stays dark on light in dark mode: many scanners don't
	read inverted codes, and the quiet zone must be lighter than the code.
-->
<div class="tern-qr {klass}" role="img" aria-label={label} style:width="{size}px" style:height="{size}px" style:background={background} data-version={code?.version} data-level={code?.level}>
	{#if code}
		<svg width={size} height={size} viewBox="0 0 {box} {box}" shape-rendering="crispEdges" aria-hidden="true">
			<rect width={box} height={box} fill={background} />
			<path d={qrPath(code, zone)} fill={color} />
		</svg>
		{#if logo}
			<div class="logo" style:background={background}>{@render logo()}</div>
		{/if}
	{:else}
		<span class="tern-qr-error">{tb('tern.ui.qr.tooLong')}</span>
	{/if}
</div>

<style>
	.tern-qr {
		position: relative;
		display: inline-flex;
		flex: none;
		align-items: center;
		justify-content: center;
		overflow: hidden;
		border-radius: var(--tern-radius-sm);
		line-height: 0;
	}
	svg {
		display: block;
		width: 100%;
		height: 100%;
	}
	.logo {
		position: absolute;
		left: 39%;
		top: 39%;
		width: 22%;
		height: 22%;
		display: flex;
		align-items: center;
		justify-content: center;
		padding: 2%;
		box-sizing: border-box;
		border-radius: 18%;
		overflow: hidden;
		line-height: normal;
	}
	.logo > :global(img),
	.logo > :global(svg) {
		width: 100%;
		height: 100%;
		object-fit: contain;
	}
	.tern-qr-error {
		padding: 0.75rem;
		color: #52525b;
		font-size: 0.8125rem;
		line-height: 1.4;
		text-align: center;
	}
</style>
