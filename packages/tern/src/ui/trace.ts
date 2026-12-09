// Helpers for TraceWaterfall: spans as a tree, the time axis and its ticks.

export interface TraceSpan {
	id: string;
	/** The span this one is part of. A missing or unknown parent makes it a root. */
	parentId?: string | null;
	name: string;
	service?: string;
	/** When it started, in milliseconds. Any origin: the earliest span is 0 on the axis. */
	start: number;
	/** How long it took, in milliseconds. */
	duration: number;
	status?: 'ok' | 'error';
	attributes?: Record<string, string | number | boolean>;
}

export interface SpanNode {
	span: TraceSpan;
	parent: SpanNode | null;
	children: SpanNode[];
	/** 1 for roots. */
	level: number;
}

/** Spans as trees by parentId, children in order of start. Cycles are broken at the first span seen again. */
export function spanTree(spans: readonly TraceSpan[]): SpanNode[] {
	const byId = new Map<string, TraceSpan>();
	for (const s of spans) if (!byId.has(s.id)) byId.set(s.id, s);
	const kids = new Map<string | null, TraceSpan[]>();
	for (const s of byId.values()) {
		const p = s.parentId != null && s.parentId !== s.id && byId.has(s.parentId) ? s.parentId : null;
		const list = kids.get(p);
		if (list) list.push(s);
		else kids.set(p, [s]);
	}
	const order = (a: TraceSpan, b: TraceSpan) => a.start - b.start || b.duration - a.duration;
	const seen = new Set<string>();
	const build = (list: TraceSpan[], parent: SpanNode | null, level: number): SpanNode[] => {
		const out: SpanNode[] = [];
		for (const s of [...list].sort(order)) {
			if (seen.has(s.id)) continue;
			seen.add(s.id);
			const node: SpanNode = { span: s, parent, children: [], level };
			node.children = build(kids.get(s.id) ?? [], node, level + 1);
			out.push(node);
		}
		return out;
	};
	const roots = build(kids.get(null) ?? [], null, 1);
	// Spans only reachable through a cycle become roots, so none is lost.
	for (const s of byId.values()) if (!seen.has(s.id)) roots.push(...build([s], null, 1));
	return roots;
}

/** The trace's extent: its first start, and the time to its last end. */
export function traceBounds(spans: readonly TraceSpan[]): { start: number; total: number } {
	if (!spans.length) return { start: 0, total: 0 };
	let first = Infinity;
	let last = -Infinity;
	for (const s of spans) {
		first = Math.min(first, s.start);
		last = Math.max(last, s.start + Math.max(0, s.duration));
	}
	return { start: first, total: last - first };
}

/** A round step for an axis of total milliseconds: 1, 2, 2.5 or 5 times a power of ten, giving about `count` ticks. */
export function tickStep(total: number, count = 5): number {
	if (!(total > 0)) return 1;
	const rough = total / count;
	const power = 10 ** Math.floor(Math.log10(rough));
	for (const m of [1, 2, 2.5, 5, 10]) if (m * power >= rough) return m * power;
	return 10 * power;
}

/** The ticks on an axis from 0 to total, at round intervals. */
export function ticks(total: number, count = 5): number[] {
	const step = tickStep(total, count);
	const out: number[] = [];
	for (let i = 0; i * step <= total + step * 1e-9; i++) out.push(round(i * step));
	return out;
}

function round(n: number): number {
	return Math.round(n * 1e6) / 1e6;
}

/** A duration for people: 0.25 ms, 42 ms, 1.5 s. */
export function formatMs(ms: number): string {
	const abs = Math.abs(ms);
	if (abs >= 1000) return `${trim((ms / 1000).toFixed(abs >= 10000 ? 1 : 2))} s`;
	if (abs >= 100 || abs === 0) return `${Math.round(ms)} ms`;
	if (abs >= 10) return `${trim(ms.toFixed(1))} ms`;
	return `${trim(ms.toFixed(2))} ms`;
}

function trim(s: string): string {
	return s.includes('.') ? s.replace(/\.?0+$/, '') : s;
}

/**
 * A color per service, in the chart palette's order: the services named
 * in `order` first, then the others as they first appear. Past the
 * palette's eight colors a service is drawn in a neutral color, so two
 * services never share one; its name is always shown in text.
 */
export function serviceColors(spans: readonly TraceSpan[], order: readonly string[] = []): Map<string, string> {
	const names: string[] = [...new Set(order)];
	for (const s of [...spans].sort((a, b) => a.start - b.start)) if (s.service && !names.includes(s.service)) names.push(s.service);
	const out = new Map<string, string>();
	names.forEach((n, i) => out.set(n, i < 8 ? `var(--tern-chart-${i + 1})` : 'var(--tern-muted)'));
	return out;
}
