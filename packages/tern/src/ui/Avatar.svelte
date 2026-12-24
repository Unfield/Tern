<script lang="ts">
	import { avatarTone, initials as initialsOf } from './avatargroup.js';

	type Props = {
		/** The person's name: the image's alt text, and the initials when there is no image. */
		name: string;
		src?: string | null;
		size?: string;
		/**
		 * The initials' colour, any CSS colour, on a light tint of it. Without it, one of eight calm colours
		 * (--tern-avatar-1-bg/-fg to --tern-avatar-8-bg/-fg) chosen by the name, the same on every page.
		 */
		color?: string;
		/** Beside or inside something that already names the person, such as a button labelled with the name: no alt text, and the initials aren't text that screen readers or voice control read. */
		decorative?: boolean;
		class?: string;
	};
	let { name, src = null, size = '2.25rem', color, decorative = false, class: klass = '' }: Props = $props();
	let failed = $state(false);
	const initials = $derived(initialsOf(name));
	const tone = $derived(avatarTone(name));
</script>

<span
	class="tern-avatar {klass}"
	style:--size={size}
	style:--avatar-bg={color ? `color-mix(in oklch, ${color} 16%, var(--tern-surface))` : `var(--tern-avatar-${tone}-bg)`}
	style:--avatar-fg={color ?? `var(--tern-avatar-${tone}-fg)`}
>
	{#if src && !failed}
		<img {src} alt={decorative ? '' : name} onerror={() => (failed = true)} />
	{:else if decorative}
		<span class="initials" data-initials={initials} aria-hidden="true"></span>
	{:else}
		<span role="img" aria-label={name}>{initials}</span>
	{/if}
</span>

<style>
	.tern-avatar {
		display: inline-grid;
		place-items: center;
		width: var(--size);
		height: var(--size);
		border-radius: 50%;
		overflow: hidden;
		background: var(--avatar-bg, var(--tern-accent-soft));
		color: var(--avatar-fg, var(--tern-accent));
		font-size: calc(var(--size) * 0.38);
		font-weight: 650;
		flex: none;
	}
	.initials::before {
		content: attr(data-initials);
	}
	img {
		width: 100%;
		height: 100%;
		object-fit: cover;
	}
</style>
