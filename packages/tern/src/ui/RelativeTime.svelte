<script lang="ts" module>
	// One timer for every RelativeTime on the page. Each one says when it
	// next needs redrawing, and the timer wakes for the earliest.
	type Clock = { due: number; tick: (now: number) => number };
	const clocks = new Set<Clock>();
	let timer: ReturnType<typeof setTimeout> | undefined;

	function schedule() {
		clearTimeout(timer);
		timer = undefined;
		if (clocks.size === 0) return;
		let due = Infinity;
		for (const c of clocks) due = Math.min(due, c.due);
		timer = setTimeout(run, Math.max(0, due - Date.now()));
	}

	function run() {
		const now = Date.now();
		// A little early still counts, so clocks due together redraw together.
		for (const c of clocks) if (c.due <= now + 250) c.due = now + c.tick(now);
		schedule();
	}

	function watch(c: Clock) {
		clocks.add(c);
		schedule();
		return () => {
			clocks.delete(c);
			schedule();
		};
	}
</script>

<script lang="ts">
	import { uiLocale } from './dates.js';
	import { untrack } from 'svelte';
	import { i18n, tb } from '../runtime/i18n.svelte.js';
	import Tooltip from './Tooltip.svelte';
	import { refreshInterval, relativeTime, toTime } from './time.js';

	type Props = {
		/** The time: a Date, milliseconds since 1970, or an ISO string such as "2026-11-10T14:02:00Z". */
		date: Date | number | string;
		/** What "now" is. Leave it out to use the clock, which keeps the text up to date; set it for tests or a fixed reference. */
		now?: Date | number | string;
		/** The locale; the app's current one by default. */
		locale?: string;
		/** How the exact time on hover and focus is written. */
		display?: Intl.DateTimeFormatOptions;
		class?: string;
	};
	let { date, now: nowProp, locale: localeProp, display = { dateStyle: 'long', timeStyle: 'short' }, class: klass = '' }: Props = $props();

	const locale = $derived(uiLocale(localeProp));
	const at = $derived(toTime(date));
	// The server renders with its clock and the browser hydrates with its
	// own: the same text unless a unit boundary passed in between.
	let clock = $state(untrack(() => (nowProp === undefined ? Date.now() : toTime(nowProp))));
	const now = $derived(nowProp === undefined ? clock : toTime(nowProp));

	$effect(() => {
		if (nowProp !== undefined || Number.isNaN(at)) return;
		const target = at;
		clock = Date.now();
		return watch({
			due: Date.now() + refreshInterval(target, Date.now()),
			tick: (t) => {
				clock = t;
				return refreshInterval(target, t);
			}
		});
	});

	const text = $derived.by(() => {
		if (Number.isNaN(at)) return '';
		const r = relativeTime(at, now);
		if (!r) return tb('tern.ui.relativeTime.now');
		try {
			return new Intl.RelativeTimeFormat(locale, { numeric: 'always' }).format(r.value, r.unit);
		} catch {
			return new Intl.RelativeTimeFormat('en', { numeric: 'always' }).format(r.value, r.unit);
		}
	});
	const exact = $derived.by(() => {
		if (Number.isNaN(at)) return '';
		try {
			return new Intl.DateTimeFormat(locale, display).format(new Date(at));
		} catch {
			return new Date(at).toISOString();
		}
	});
</script>

<Tooltip text={exact}>
	{#snippet children(props)}
		<!-- svelte-ignore a11y_no_noninteractive_tabindex -->
		<time class="tern-relative-time {klass}" datetime={Number.isNaN(at) ? undefined : new Date(at).toISOString()} tabindex="0" {...props}>{text}</time>
	{/snippet}
</Tooltip>

<style>
	.tern-relative-time {
		border-radius: 2px;
		cursor: default;
	}
	/* The dotted underline says "hover for the full date". Without a
	   pointer that can hover (touch screens, Tern Native on a phone) it
	   would read as a link. */
	@media (hover: hover) {
		.tern-relative-time {
			text-decoration: underline dotted color-mix(in oklch, currentColor 50%, transparent);
			text-underline-offset: 0.2em;
		}
	}
	.tern-relative-time:focus-visible {
		outline: 2px solid var(--tern-ring);
		outline-offset: 2px;
	}
</style>
