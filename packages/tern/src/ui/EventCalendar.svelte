<script lang="ts">
	import { tick } from 'svelte';
	import { tb } from '../runtime/i18n.svelte.js';
	import ToggleGroup from './ToggleGroup.svelte';
	import { addDays, addMonths, format, localeWeekStart, monthGrid, parse, today, type ISODate } from './dates.js';
	import { formatTime, isoTime, localeHour12, type ISOTime } from './clock.js';
	import { columns as dayColumns, lcm, place, segments, type CalendarEvent, type Placed, type Segment } from './events.js';

	export type CalendarView = 'month' | 'week' | 'day';

	type Props = {
		events: CalendarEvent[];
		/** month, week or day; bind it. */
		view?: CalendarView;
		/** The day shown: its month, its week or itself; bind it. */
		date?: ISODate;
		/** The views offered in the toolbar. */
		views?: CalendarView[];
		/** The first and last hour of the day in week and day view. */
		startHour?: number;
		endHour?: number;
		/** The hour week and day view scroll to when they open (in a browser). */
		scrollToHour?: number;
		/** How many bars a day shows in month view before "+2 more". */
		maxLanes?: number;
		/** The first day of the week, 0 for Sunday; the locale's by default. */
		weekStart?: number;
		locale?: string;
		/** A 12-hour clock; the locale's by default. */
		hour12?: boolean;
		/** Names the calendar for screen readers. */
		label?: string;
		/** Runs when an event is clicked or chosen with Enter. */
		onevent?: (event: CalendarEvent) => void;
		/** Runs for a click or Enter on an empty day (month view) or half hour (week and day view). */
		onslot?: (slot: { date: ISODate; time?: ISOTime }) => void;
		class?: string;
	};
	let {
		events,
		view = $bindable('month'),
		date = $bindable(today()),
		views = ['month', 'week', 'day'],
		startHour = 0,
		endHour = 24,
		scrollToHour = 8,
		maxLanes = 3,
		weekStart,
		locale,
		hour12: hour12Prop,
		label,
		onevent,
		onslot,
		class: klass = ''
	}: Props = $props();

	const uid = $props.id();
	const id = `tern-eventcalendar-${uid}`;
	const h12 = $derived(hour12Prop ?? localeHour12(locale));
	const first = $derived(weekStart ?? localeWeekStart(locale));
	const placed = $derived(events.map(place).filter((p): p is Placed => p !== null));
	const now = today();

	// Month view.
	const weeks = $derived(monthGrid(date, first));
	const month = $derived(date.slice(0, 7));
	const rows = $derived(weeks.map((days) => ({ days, ...segments(placed, days) })));

	// Week and day view.
	const dow = $derived((parse(date).getUTCDay() - first + 7) % 7);
	const days = $derived(view === 'day' ? [date] : Array.from({ length: 7 }, (_, i) => addDays(date, i - dow)));
	const allDay = $derived(segments(placed.filter((p) => p.spans), days));
	const lo = $derived(Math.max(0, Math.min(23, Math.floor(startHour))));
	const hi = $derived(Math.max(lo + 1, Math.min(24, Math.ceil(endHour))));
	// Pixels per quarter hour: an event is at least half an hour (columns()
	// gives short ones that), so it is at least 26px tall, enough to tap.
	const ROW = 13;
	// A day column's width, to stack overlapping events instead of placing
	// them side by side when they would be too narrow to tap. 0 natively,
	// where elements have no measured width: side by side.
	let bodyWidth = $state(0);
	const colWidth = $derived(bodyWidth > 0 ? (bodyWidth - 56) / days.length : 0);
	const TAP = 28;
	/** A narrow column's events overlap, each indented a little more, at least TAP wide. */
	function indent(col: number, cols: number): number | null {
		if (!colWidth || cols < 2 || colWidth / cols >= TAP) return null;
		return Math.max(0, Math.floor((col * (colWidth - TAP)) / (cols - 1)));
	}
	const quarters = $derived((hi - lo) * 4);
	const halfHours = $derived((hi - lo) * 2);
	const timed = $derived(
		days.map((d) => {
			const slots = dayColumns(placed, d)
				.map((s) => ({ ...s, from: Math.max(s.from, lo * 60), to: Math.min(s.to, hi * 60) }))
				.filter((s) => s.to > s.from);
			let width = lcm([...new Set(slots.map((s) => s.cols))]);
			if (width > 60) width = Math.max(...slots.map((s) => s.cols));
			return { day: d, slots, width: Math.max(1, width) };
		})
	);
	const cols = $derived(`3.5rem repeat(${days.length}, minmax(0, 1fr))`);
	const weekdayNames = $derived(weeks[0]!.map((d) => ({ short: format(d, locale, { weekday: 'short' }), long: format(d, locale, { weekday: 'long' }) })));

	const title = $derived.by(() => {
		if (view === 'month') return format(date, locale, { month: 'long', year: 'numeric' });
		if (view === 'day') return format(date, locale, { weekday: 'long', month: 'long', day: 'numeric', year: 'numeric' });
		const a = days[0]!;
		const b = days[days.length - 1]!;
		const sameYear = a.slice(0, 4) === b.slice(0, 4);
		return `${format(a, locale, sameYear ? { month: 'short', day: 'numeric' } : { month: 'short', day: 'numeric', year: 'numeric' })} – ${format(b, locale, { month: 'short', day: 'numeric', year: 'numeric' })}`;
	});

	const hourLabel = (h: number) => {
		try {
			return new Intl.DateTimeFormat(locale || undefined, { hour: 'numeric', hour12: h12, timeZone: 'UTC' }).format(new Date(Date.UTC(2026, 0, 1, h)));
		} catch {
			return formatTime(h * 60, locale, h12);
		}
	};
	const longDay = (d: ISODate) => format(d, locale, { weekday: 'long', month: 'long', day: 'numeric', year: 'numeric' });
	const shortDay = (d: ISODate) => format(d, locale, { month: 'short', day: 'numeric' });
	/** When an event is, read after its title: the title is the visible text, and so the start of its name. */
	function when(p: Placed): string {
		if (p.allDay) {
			const days = p.startDay === p.endDay ? longDay(p.startDay) : `${shortDay(p.startDay)} – ${shortDay(p.endDay)}`;
			return `, ${days}, ${tb('tern.ui.eventCalendar.allDay')}`;
		}
		const start = `${longDay(p.startDay)}, ${formatTime(p.startMin, locale, h12)}`;
		const end = p.endDay === p.startDay ? formatTime(p.endMin % 1440, locale, h12) : `${shortDay(p.endDay)}, ${formatTime(p.endMin % 1440, locale, h12)}`;
		return `, ${start} – ${end}`;
	}

	function move(n: number) {
		date = view === 'month' ? addMonths(date, n) : addDays(date, n * (view === 'week' ? 7 : 1));
	}

	// Month view: a roving tabindex over the days, as Calendar has.
	let grid = $state<HTMLDivElement>();
	async function focusDay(d: ISODate) {
		date = d;
		await tick();
		grid?.querySelector<HTMLElement>(`[data-date="${d}"]`)?.focus();
	}
	function dayKey(e: KeyboardEvent, d: ISODate) {
		const col = (parse(d).getUTCDay() - first + 7) % 7;
		const moves: Record<string, () => ISODate> = {
			ArrowRight: () => addDays(d, 1),
			ArrowLeft: () => addDays(d, -1),
			ArrowDown: () => addDays(d, 7),
			ArrowUp: () => addDays(d, -7),
			Home: () => addDays(d, -col),
			End: () => addDays(d, 6 - col),
			PageDown: () => addMonths(d, 1),
			PageUp: () => addMonths(d, -1)
		};
		if (!(e.key in moves)) return;
		e.preventDefault();
		focusDay(moves[e.key]!());
	}
	function more(row: { segments: Segment[] }, col: number): number {
		return row.segments.filter((s) => s.lane >= maxLanes && s.col <= col && s.col + s.span > col).length;
	}
	function showDay(d: ISODate) {
		date = d;
		view = views.includes('day') ? 'day' : 'week';
	}

	// Week and day view: a roving tabindex over the half hours.
	let focusSlot = $state({ day: 0, slot: -1 });
	const slotTab = $derived(focusSlot.slot < 0 ? { day: Math.max(0, days.indexOf(now)), slot: Math.max(0, Math.min(halfHours - 1, (scrollToHour - lo) * 2)) } : focusSlot);
	let body = $state<HTMLDivElement>();
	async function focusSlotAt(day: number, slot: number) {
		focusSlot = { day: Math.max(0, Math.min(days.length - 1, day)), slot: Math.max(0, Math.min(halfHours - 1, slot)) };
		await tick();
		body?.querySelector<HTMLElement>(`[data-slot="${focusSlot.day}-${focusSlot.slot}"]`)?.focus();
	}
	function slotKey(e: KeyboardEvent, day: number, slot: number) {
		const moves: Record<string, [number, number]> = {
			ArrowDown: [day, slot + 1],
			ArrowUp: [day, slot - 1],
			ArrowRight: [day + 1, slot],
			ArrowLeft: [day - 1, slot],
			Home: [day, 0],
			End: [day, halfHours - 1],
			PageDown: [day, slot + 8],
			PageUp: [day, slot - 8]
		};
		if (!(e.key in moves)) return;
		e.preventDefault();
		const [d, s] = moves[e.key]!;
		focusSlotAt(d, s);
	}
	const slotTime = (slot: number) => isoTime(lo * 60 + slot * 30);

	// Open week and day view at the morning, where a browser can scroll.
	$effect(() => {
		if ((view === 'week' || view === 'day') && body) body.scrollTop = Math.max(0, (scrollToHour - lo) * 4 * ROW - 8);
	});

	// Where "now" is, redrawn each minute.
	let clock = $state(new Date());
	$effect(() => {
		const t = setInterval(() => (clock = new Date()), 60_000);
		return () => clearInterval(t);
	});
	const nowMin = $derived(clock.getHours() * 60 + clock.getMinutes());

	const color = (p: Placed) => p.event.color ?? 'var(--tern-accent)';
</script>

<div class="tern-eventcalendar {klass}" role="group" aria-labelledby={label ? undefined : `${id}-title`} aria-label={label}>
	<div class="toolbar tern-size-sm">
		<div class="nav">
			<button type="button" class="tool" onclick={() => (date = today())}>{tb('tern.ui.eventCalendar.today')}</button>
			<button type="button" class="tool icon" aria-label={tb(`tern.ui.eventCalendar.previous.${view}`)} onclick={() => move(-1)}>
				<svg aria-hidden="true" viewBox="0 0 16 16" width="16" height="16"><path d="M10 4l-4 4 4 4" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round" /></svg>
			</button>
			<button type="button" class="tool icon" aria-label={tb(`tern.ui.eventCalendar.next.${view}`)} onclick={() => move(1)}>
				<svg aria-hidden="true" viewBox="0 0 16 16" width="16" height="16"><path d="M6 4l4 4-4 4" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round" /></svg>
			</button>
			<h2 class="title" id="{id}-title" aria-live="polite">{title}</h2>
		</div>
		{#if views.length > 1}
			<ToggleGroup
				size="sm"
				label={tb('tern.ui.eventCalendar.view')}
				options={views.map((v) => ({ value: v, label: tb(`tern.ui.eventCalendar.${v}`) }))}
				value={view}
				onchange={(v) => {
					if (typeof v === 'string') view = v as CalendarView;
				}}
			/>
		{/if}
	</div>

	{#if view === 'month'}
		<div class="month" bind:this={grid}>
			<div class="weekdays" aria-hidden="true">
				{#each weekdayNames as w (w.long)}<span>{w.short}</span>{/each}
			</div>
			{#each rows as row (row.days[0])}
				<div class="week" style:grid-template-rows="1.75rem repeat({maxLanes}, 1.5rem) 1.5rem">
					{#each row.days as d, i (d)}
						<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions (the day's button does the same from the keyboard) -->
						<div class="cell" class:outside={d.slice(0, 7) !== month} class:today={d === now} style:grid-column="{i + 1}" onclick={() => onslot?.({ date: d })}></div>
						<button
							type="button"
							class="daynum"
							class:outside={d.slice(0, 7) !== month}
							style:grid-column="{i + 1}"
							data-date={d}
							tabindex={d === date ? 0 : -1}
							aria-label={longDay(d)}
							aria-current={d === now ? 'date' : undefined}
							onclick={() => {
								date = d;
								onslot?.({ date: d });
							}}
							onkeydown={(e) => dayKey(e, d)}
						>
							{Number(d.slice(8))}
						</button>
						{@const hidden = more(row, i)}
						{#if hidden}
							<button type="button" class="more" style:grid-column="{i + 1}" style:grid-row="{maxLanes + 2}" onclick={() => showDay(d)}>{tb('tern.ui.eventCalendar.more', { n: hidden })}</button>
						{/if}
					{/each}
					{#each row.segments.filter((s) => s.lane < maxLanes) as s (`${s.placed.event.id}`)}
						<button
							type="button"
							class="event bar"
							class:spans={s.placed.spans}
							class:before={s.before}
							class:after={s.after}
							style:grid-column="{s.col + 1} / span {s.span}"
							style:grid-row={s.lane + 2}
							style:--event={color(s.placed)}
							onclick={() => onevent?.(s.placed.event)}
						>
							{#if !s.placed.spans}<span class="dot" aria-hidden="true"></span><span class="time" aria-hidden="true">{formatTime(s.placed.startMin, locale, h12)}</span>{/if}
							<span class="name">{s.placed.event.title}</span><span class="tern-sr-only">{when(s.placed)}</span>
						</button>
					{/each}
				</div>
			{/each}
		</div>
	{:else}
		<div class="timegrid">
			<div class="dayheads" aria-hidden="true" style:grid-template-columns={cols}>
				<span></span>
				{#each days as d (d)}
					<span class="dayhead" class:today={d === now}>
						<span class="wd">{format(d, locale, { weekday: 'short' })}</span>
						<span class="dn">{Number(d.slice(8))}</span>
					</span>
				{/each}
			</div>
			{#if allDay.lanes > 0}
				<div class="allday" style:grid-template-columns={cols} style:grid-template-rows="repeat({allDay.lanes}, 1.5rem)">
					<span class="gutter-label" style:grid-row="1 / -1">{tb('tern.ui.eventCalendar.allDay')}</span>
					{#each allDay.segments as s (`${s.placed.event.id}`)}
						<button
							type="button"
							class="event bar spans"
							class:before={s.before}
							class:after={s.after}
							style:grid-column="{s.col + 2} / span {s.span}"
							style:grid-row={s.lane + 1}
							style:--event={color(s.placed)}
							onclick={() => onevent?.(s.placed.event)}
						>
							<span class="name">{s.placed.event.title}</span><span class="tern-sr-only">{when(s.placed)}</span>
						</button>
					{/each}
				</div>
			{/if}
			<!-- Events are as tall as they last: sizes differ on purpose (data-mixed-sizes, for the gallery's row checks). -->
			<div class="body" bind:this={body} bind:clientWidth={bodyWidth} data-mixed-sizes>
				<div class="hours" style:grid-template-columns={cols} style:grid-template-rows="repeat({quarters}, {ROW}px)">
					{#each Array.from({ length: hi - lo }, (_, i) => lo + i) as h (h)}
						<span class="hour" style:grid-row="{(h - lo) * 4 + 1} / span 4">{h === lo ? '' : hourLabel(h)}</span>
					{/each}
					{#each timed as t, di (t.day)}
						<div class="daycol" role="group" aria-label={longDay(t.day)} style:grid-column={di + 2} style:grid-template-rows="repeat({quarters}, {ROW}px)" style:grid-template-columns="repeat({t.width}, minmax(0, 1fr))">
							{#each Array.from({ length: halfHours }, (_, i) => i) as s (s)}
								<button
									type="button"
									class="slot"
									class:hour-start={s % 2 === 0}
									style:grid-row="{s * 2 + 1} / span 2"
									data-slot="{di}-{s}"
									tabindex={slotTab.day === di && slotTab.slot === s ? 0 : -1}
									aria-label="{formatTime(lo * 60 + s * 30, locale, h12)}"
									onclick={() => onslot?.({ date: t.day, time: slotTime(s) })}
									onfocus={() => (focusSlot = { day: di, slot: s })}
									onkeydown={(e) => slotKey(e, di, s)}
								></button>
							{/each}
							{#each t.slots as s (`${s.placed.event.id}`)}
								{@const span = Math.max(1, Math.floor(t.width / s.cols))}
								{@const inset = indent(s.col, s.cols)}
								{@const minutes = s.placed.endMin - s.placed.startMin}
								<button
									type="button"
									class="event block"
									class:short={minutes < 30}
									class:stacked={inset !== null}
									style:grid-row="{Math.floor((s.from - lo * 60) / 15) + 1} / {Math.max(Math.floor((s.from - lo * 60) / 15) + 2, Math.ceil((s.to - lo * 60) / 15) + 1)}"
									style:grid-column={inset === null ? `${s.col * span + 1} / span ${span}` : '1 / -1'}
									style:margin-left={inset === null ? undefined : `${inset}px`}
									style:--event={color(s.placed)}
									onclick={() => onevent?.(s.placed.event)}
								>
									<span class="name">{s.placed.event.title}</span><span class="tern-sr-only">{when(s.placed)}</span>
									{#if minutes >= 45}<span class="time" aria-hidden="true">{formatTime(s.placed.startMin, locale, h12)} – {formatTime(s.placed.endMin % 1440, locale, h12)}</span>{/if}
								</button>
							{/each}
							{#if t.day === now && nowMin >= lo * 60 && nowMin < hi * 60}
								<span class="now" aria-hidden="true" style:grid-row={Math.floor((nowMin - lo * 60) / 15) + 1} style:margin-top="{((nowMin % 15) / 15) * ROW}px"></span>
							{/if}
						</div>
					{/each}
				</div>
			</div>
		</div>
	{/if}
</div>

<style>
	.tern-eventcalendar {
		display: flex;
		flex-direction: column;
		gap: 0.75rem;
		min-width: 0;
		color: var(--tern-fg);
		font-size: 0.875rem;
	}
	.toolbar {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: 0.5rem 1rem;
	}
	.nav {
		display: flex;
		align-items: center;
		gap: 0.375rem;
		min-width: 0;
	}
	/* A week across two years is wider than a phone: it takes two lines. */
	.title {
		min-width: 0;
		margin: 0 0 0 0.375rem;
		font-size: 1rem;
		font-weight: 600;
		line-height: 1.25;
		text-wrap: balance;
	}
	.tool {
		display: inline-flex;
		flex: none;
		align-items: center;
		justify-content: center;
		height: var(--tern-control-height);
		padding: 0 0.75rem;
		font: inherit;
		font-size: 0.8125rem;
		font-weight: 550;
		color: var(--tern-fg);
		background: var(--tern-surface);
		border: 1px solid var(--tern-border-strong);
		border-radius: var(--tern-radius-sm);
		cursor: pointer;
	}
	.tool.icon {
		width: var(--tern-control-height);
		padding: 0;
		color: var(--tern-muted);
	}
	.tool:hover {
		background: var(--tern-surface-2);
	}
	.tool:focus-visible,
	.daynum:focus-visible,
	.more:focus-visible,
	.event:focus-visible,
	.slot:focus-visible {
		outline: 2px solid var(--tern-ring);
		outline-offset: -1px;
		z-index: 3;
	}

	/* Month */
	.month {
		border: 1px solid var(--tern-border);
		border-radius: var(--tern-radius);
		overflow: hidden;
		background: var(--tern-surface);
	}
	.weekdays,
	.week {
		display: grid;
		grid-template-columns: repeat(7, minmax(0, 1fr));
	}
	.weekdays span {
		padding: 0.375rem 0.5rem;
		font-size: 0.75rem;
		font-weight: 600;
		color: var(--tern-muted);
		border-bottom: 1px solid var(--tern-border);
	}
	.week {
		row-gap: 2px;
		padding-bottom: 2px;
	}
	.week + .week {
		border-top: 1px solid var(--tern-border);
	}
	.cell {
		grid-row: 1 / -1;
		margin-bottom: -2px;
	}
	.cell:not(:first-child) {
		border-left: 1px solid var(--tern-border);
	}
	.cell.outside {
		background: var(--tern-surface-2);
	}
	.daynum {
		grid-row: 1;
		justify-self: start;
		display: grid;
		place-items: center;
		min-width: 1.5rem;
		height: 1.5rem;
		margin: 0.25rem 0 0 0.25rem;
		padding: 0 0.25rem;
		font: inherit;
		font-size: 0.75rem;
		font-weight: 600;
		font-variant-numeric: tabular-nums;
		color: var(--tern-fg);
		background: transparent;
		border: 0;
		border-radius: 999px;
		cursor: pointer;
	}
	.daynum.outside {
		color: var(--tern-muted);
	}
	.daynum[aria-current='date'] {
		color: var(--tern-accent-fg);
		background: var(--tern-accent);
	}
	.daynum:hover:not([aria-current='date']) {
		background: var(--tern-surface-2);
	}
	.more {
		justify-self: start;
		margin: 0 0.25rem;
		padding: 0 0.25rem;
		font: inherit;
		font-size: 0.6875rem;
		font-weight: 600;
		color: var(--tern-muted);
		background: transparent;
		border: 0;
		border-radius: 4px;
		cursor: pointer;
	}
	.more:hover {
		color: var(--tern-fg);
	}
	.event {
		position: relative;
		display: flex;
		align-items: center;
		gap: 0.25rem;
		min-width: 0;
		overflow: hidden;
		font: inherit;
		font-size: 0.75rem;
		text-align: start;
		color: var(--tern-fg);
		border: 0;
		cursor: pointer;
	}
	.bar {
		margin: 0 3px;
		padding: 0 0.375rem;
		background: transparent;
		border-radius: 4px;
		white-space: nowrap;
	}
	.bar:hover {
		background: var(--tern-surface-2);
	}
	.bar.spans {
		color: var(--tern-fg);
		background: color-mix(in oklch, var(--event) 18%, var(--tern-surface));
		border-left: 3px solid var(--event);
	}
	.bar.before {
		margin-left: 0;
		border-left-width: 0;
		border-top-left-radius: 0;
		border-bottom-left-radius: 0;
	}
	.bar.after {
		margin-right: 0;
		border-top-right-radius: 0;
		border-bottom-right-radius: 0;
	}
	.dot {
		flex: none;
		width: 0.4375rem;
		height: 0.4375rem;
		border-radius: 50%;
		background: var(--event);
	}
	.bar .time {
		flex: none;
		color: var(--tern-muted);
		font-variant-numeric: tabular-nums;
	}
	.name {
		overflow: hidden;
		text-overflow: ellipsis;
		font-weight: 550;
	}

	/* Week and day */
	.timegrid {
		display: flex;
		flex-direction: column;
		border: 1px solid var(--tern-border);
		border-radius: var(--tern-radius);
		overflow: hidden;
		background: var(--tern-surface);
	}
	.dayheads,
	.allday,
	.hours {
		display: grid;
	}
	/* The same columns as the body's, whose scrollbar takes room. */
	.dayheads,
	.allday {
		overflow-y: hidden;
		scrollbar-gutter: stable;
	}
	.dayheads {
		border-bottom: 1px solid var(--tern-border);
	}
	.dayhead {
		display: flex;
		flex-direction: column;
		align-items: center;
		padding: 0.375rem 0;
		border-left: 1px solid var(--tern-border);
	}
	.wd {
		font-size: 0.6875rem;
		font-weight: 600;
		text-transform: uppercase;
		color: var(--tern-muted);
	}
	.dn {
		display: grid;
		place-items: center;
		min-width: 1.75rem;
		height: 1.75rem;
		font-size: 1rem;
		font-weight: 600;
		border-radius: 999px;
	}
	.dayhead.today .dn {
		color: var(--tern-accent-fg);
		background: var(--tern-accent);
	}
	.allday {
		row-gap: 2px;
		padding: 2px 0;
		border-bottom: 1px solid var(--tern-border);
	}
	.gutter-label {
		grid-column: 1;
		align-self: center;
		padding: 0 0.375rem;
		font-size: 0.6875rem;
		color: var(--tern-muted);
		text-align: end;
	}
	.body {
		max-height: 36rem;
		overflow-y: auto;
		scrollbar-gutter: stable;
	}
	.hour {
		grid-column: 1;
		margin-top: -0.5rem;
		padding-right: 0.5rem;
		font-size: 0.6875rem;
		color: var(--tern-muted);
		text-align: end;
		white-space: nowrap;
	}
	.daycol {
		grid-row: 1 / -1;
		display: grid;
		position: relative;
		border-left: 1px solid var(--tern-border);
	}
	.slot {
		grid-column: 1 / -1;
		padding: 0;
		background: transparent;
		border: 0;
		border-top: 1px solid color-mix(in oklch, var(--tern-border) 50%, transparent);
		cursor: pointer;
	}
	.slot.hour-start {
		border-top-color: var(--tern-border);
	}
	.slot:hover {
		background: var(--tern-surface-2);
	}
	.block {
		flex-direction: column;
		align-items: stretch;
		justify-content: flex-start;
		gap: 0;
		margin: 1px 2px 1px 1px;
		padding: 0.125rem 0.375rem;
		background: color-mix(in oklch, var(--event) 18%, var(--tern-surface));
		border-left: 3px solid var(--event);
		border-radius: 4px;
		line-height: 1.25;
		z-index: 1;
	}
	.block:hover {
		background: color-mix(in oklch, var(--event) 28%, var(--tern-surface));
	}
	.block .name,
	.block .time {
		flex: none;
		overflow: hidden;
		white-space: nowrap;
		text-overflow: ellipsis;
	}
	.block .time {
		font-size: 0.6875rem;
		color: var(--tern-muted);
		font-variant-numeric: tabular-nums;
	}
	/* Under half an hour: one small line. */
	/* Overlapping events in a narrow column: each a little further in, over the one before. */
	.block.stacked {
		margin-right: 1px;
		box-shadow: -1px 0 0 var(--tern-surface);
	}
	.block.short {
		justify-content: center;
		margin-block: 0;
		padding-block: 0;
		font-size: 0.6875rem;
		line-height: 1;
	}
	.now {
		grid-column: 1 / -1;
		align-self: start;
		height: 2px;
		background: var(--tern-danger);
		pointer-events: none;
		z-index: 2;
	}
</style>
