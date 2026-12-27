<script lang="ts">
	import { tb } from '../runtime/i18n.svelte.js';
	import { uiLocale } from './dates.js';
	import { avatarPlace, avatarSlots, avatarTone, initials, type AvatarPerson } from './avatargroup.js';

	type Props = {
		/** The people, in the order their circles go: top left first. */
		people: AvatarPerson[];
		/** The whole group's width and height, as Avatar's size. */
		size?: string;
		/** How many circles at most, 1 to 4. */
		max?: number;
		/** With more people than max, make the last circle "+N" for the rest. */
		more?: boolean;
		/** What a screen reader says for the group. Without it, the names. */
		label?: string;
		class?: string;
	};
	let { people, size = '2.25rem', max = 2, more = false, label, class: klass = '' }: Props = $props();

	const slots = $derived(avatarSlots(people, max, more));
	const count = $derived(slots.shown.length + (slots.rest > 0 && more ? 1 : 0));
	let failed = $state<Record<string, boolean>>({});

	function names(list: string[]): string {
		if (list.length < 2) return list[0] ?? '';
		try {
			return new Intl.ListFormat(uiLocale(), { type: 'conjunction' }).format(list);
		} catch {
			return list.join(', ');
		}
	}
	const said = $derived(
		label ??
			(slots.rest > 0
				? tb('tern.ui.avatargroup.more', { names: slots.shown.map((p) => p.name).join(', '), count: slots.rest })
				: names(slots.shown.map((p) => p.name)))
	);
</script>

<span class="tern-avatar-group {klass}" style:--size={size} role="img" aria-label={said}>
	{#each slots.shown as p, i (i)}
		{const at = $derived(avatarPlace(i, count))}
		<span class={['face', { solo: count === 1 }]} style:--x={at.x} style:--y={at.y} style:--d={at.d} style:--tone="var(--tern-avatar-{avatarTone(p.name)}-bg)" style:--tone-fg="var(--tern-avatar-{avatarTone(p.name)}-fg)" aria-hidden="true">
			{#if p.src && !failed[`${i}:${p.src}`]}
				<img src={p.src} alt="" onerror={() => (failed[`${i}:${p.src}`] = true)} />
			{:else}
				{initials(p.name)}
			{/if}
		</span>
	{/each}
	{#if more && slots.rest > 0}
		{const at = $derived(avatarPlace(count - 1, count))}
		<span class="face rest" style:--x={at.x} style:--y={at.y} style:--d={at.d} aria-hidden="true">+{slots.rest}</span>
	{/if}
</span>

<style>
	.tern-avatar-group {
		position: relative;
		display: inline-block;
		width: var(--size);
		height: var(--size);
		flex: none;
		vertical-align: middle;
	}
	.face {
		position: absolute;
		left: calc(var(--size) * var(--x));
		top: calc(var(--size) * var(--y));
		width: calc(var(--size) * var(--d));
		height: calc(var(--size) * var(--d));
		box-sizing: border-box;
		display: grid;
		place-items: center;
		border-radius: 50%;
		overflow: hidden;
		/* A ring in the colour behind the group, so overlapping faces stay apart. */
		border: max(1px, calc(var(--size) * 0.04)) solid var(--tern-avatar-group-ring, var(--tern-bg));
		background: var(--tone, var(--tern-accent-soft));
		color: var(--tone-fg, var(--tern-accent));
		font-size: calc(var(--size) * var(--d) * 0.4);
		font-weight: 650;
		line-height: 1;
	}
	.solo {
		border: 0;
		font-size: calc(var(--size) * 0.38);
	}
	.rest {
		background: var(--tern-border);
		color: var(--tern-fg);
		font-size: calc(var(--size) * var(--d) * 0.36);
	}
	img {
		width: 100%;
		height: 100%;
		object-fit: cover;
	}
</style>
