<script lang="ts">
	import { tb } from '../runtime/i18n.svelte.js';
	import { durationISO, durationParts, formatDuration } from './time.js';

	type Props = {
		/** The length of time in milliseconds. */
		ms?: number;
		/** The length of time in seconds, when it isn't given in milliseconds. */
		seconds?: number;
		/** Sets the decimal separator; the current one by default. */
		locale?: string;
		class?: string;
	};
	let { ms, seconds, locale, class: klass = '' }: Props = $props();

	const value = $derived(ms ?? (seconds === undefined ? 0 : seconds * 1000));
	const text = $derived(formatDuration(value, locale));
	// Screen readers hear "1 minute 42 seconds", not "1 m 42 s".
	const words = $derived(
		(value < 0 ? '-' : '') +
			durationParts(value)
				.map((p) => tb(`tern.ui.duration.${p.unit}`, { n: p.n }))
				.join(' ')
	);
</script>

<time class="tern-duration {klass}" datetime={durationISO(value)}><span aria-hidden="true">{text}</span><span class="tern-sr-only">{words}</span></time>

<style>
	.tern-duration {
		font-variant-numeric: tabular-nums;
		white-space: nowrap;
	}
</style>
