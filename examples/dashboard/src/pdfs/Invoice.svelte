<script module lang="ts">
	type Line = { description: string; hours: number; rate: number; amount: number };
	type Entry = { date: string; task: string; hours: number };

	// Props for the preview at /__tern/pdfs/Invoice under tern dev: enough
	// time entries to fill a few pages.
	const tasks = ['Audit current pages', 'Wireframes', 'Pick a font pairing', 'Build the pricing page', 'Accessibility review', 'Launch checklist'];
	const log: Entry[] = Array.from({ length: 90 }, (_, i) => ({
		date: `Oct ${(i % 28) + 1}, 2026`,
		task: tasks[i % tasks.length]!,
		hours: 1 + ((i * 5) % 13) / 4
	}));
	const lines: Line[] = tasks.map((t, i) => {
		const hours = log.filter((e) => e.task === t).reduce((s, e) => s + e.hours, 0);
		const rate = [120, 95, 80][i % 3]!;
		return { description: t, hours, rate, amount: hours * rate };
	});
	const subtotal = lines.reduce((s, l) => s + l.amount, 0);
	export const preview = {
		number: 'INV-2026-0001',
		issued: 'December 14, 2026',
		due: 'January 13, 2027',
		customer: 'Ada Lovelace',
		email: 'ada@example.com',
		project: 'Website redesign',
		lines,
		log,
		subtotal,
		taxRate: 0.19,
		tax: subtotal * 0.19,
		total: subtotal * 1.19
	};
</script>

<script lang="ts">
	import { Document, PageFooter, PageHeader, PageNumber, PageCount } from '@ternkit/tern/pdf';

	let {
		number,
		issued,
		due,
		customer,
		email,
		project,
		lines,
		log,
		subtotal,
		taxRate,
		tax,
		total
	}: {
		number: string;
		issued: string;
		due: string;
		customer: string;
		email: string;
		project: string;
		lines: Line[];
		log: Entry[];
		subtotal: number;
		taxRate: number;
		tax: number;
		total: number;
	} = $props();

	const money = (n: number) => '€' + n.toFixed(2).replace(/\B(?=(\d{3})+(?!\d))/g, ',');
	const hours = (n: number) => n.toFixed(2);
</script>

<Document title="Invoice {number}" size="A4" margin="16mm 18mm">
	<PageHeader class="running">
		<span class="brand">Acme Studio</span>
		<span>Invoice {number}</span>
	</PageHeader>
	<PageFooter class="running">
		<span>Acme Studio · 1 Market Street · Springfield · billing@acme.example</span>
		<span>Page <PageNumber /> of <PageCount /></span>
	</PageFooter>

	<div class="top">
		<div>
			<h1>Invoice</h1>
			<p class="muted">{number}</p>
		</div>
		<div class="paid-to">
			<strong>Acme Studio</strong><br />
			1 Market Street<br />
			Springfield<br />
			<a href="mailto:billing@acme.example">billing@acme.example</a>
		</div>
	</div>

	<div class="meta">
		<div>
			<p class="label">Billed to</p>
			<p><strong>{customer}</strong>{#if email}<br />{email}{/if}</p>
		</div>
		<div>
			<p class="label">Project</p>
			<p>{project}</p>
		</div>
		<div>
			<p class="label">Issued</p>
			<p>{issued}</p>
		</div>
		<div>
			<p class="label">Due</p>
			<p>{due}</p>
		</div>
	</div>

	<table class="lines">
		<thead>
			<tr><th>Description</th><th class="num">Hours</th><th class="num">Rate</th><th class="num">Amount</th></tr>
		</thead>
		<tbody>
			{#each lines as line, i (i)}
				<tr><td>{line.description}</td><td class="num">{hours(line.hours)}</td><td class="num">{money(line.rate)}</td><td class="num">{money(line.amount)}</td></tr>
			{/each}
		</tbody>
	</table>

	<div class="totals">
		<div class="row"><span>Subtotal</span><span>{money(subtotal)}</span></div>
		<div class="row"><span>Tax ({Math.round(taxRate * 100)}%)</span><span>{money(tax)}</span></div>
		<div class="row total"><span>Total due</span><span>{money(total)}</span></div>
	</div>

	<p class="note">Please pay within 30 days to IBAN DE00 0000 0000 0000 0000 00, quoting <strong>{number}</strong>. Thank you for your business.</p>

	{#if log.length}
		<section class="log">
			<h2>Time log</h2>
			<p class="muted">The hours behind each line, by day.</p>
			<table>
				<thead>
					<tr><th>Date</th><th>Task</th><th class="num">Hours</th></tr>
				</thead>
				<tbody>
					{#each log as entry, i (i)}
						<tr><td class="date">{entry.date}</td><td>{entry.task}</td><td class="num">{hours(entry.hours)}</td></tr>
					{/each}
				</tbody>
			</table>
		</section>
	{/if}
</Document>

<style>
	:global(body) {
		font-family: Go, sans-serif;
		font-size: 10pt;
		line-height: 1.45;
		color: #1f2937;
	}
	:global(.running) {
		display: flex;
		justify-content: space-between;
		font-size: 8pt;
		color: #6b7280;
	}
	:global(header.running) {
		border-bottom: 1px solid #e5e7eb;
		padding-bottom: 6pt;
		margin-bottom: 14pt;
	}
	:global(footer.running) {
		border-top: 1px solid #e5e7eb;
		padding-top: 6pt;
		margin-top: 14pt;
	}
	.brand {
		font-weight: bold;
		color: #4f46e5;
	}
	.top {
		display: flex;
		justify-content: space-between;
		align-items: flex-start;
	}
	h1 {
		font-size: 26pt;
		margin: 0;
		color: #111827;
	}
	h2 {
		font-size: 14pt;
		margin: 0 0 2pt;
	}
	p {
		margin: 0;
	}
	.muted {
		color: #6b7280;
	}
	.paid-to {
		text-align: right;
		font-size: 9pt;
	}
	a {
		color: #4f46e5;
		text-decoration: none;
	}
	.meta {
		display: flex;
		gap: 16pt;
		margin: 22pt 0;
		padding: 10pt 12pt;
		background: #f9fafb;
		border-radius: 6pt;
	}
	.meta > div {
		flex: 1;
	}
	.label {
		font-size: 7.5pt;
		text-transform: uppercase;
		letter-spacing: 0.6pt;
		color: #6b7280;
		margin-bottom: 2pt;
	}
	table {
		width: 100%;
		border-collapse: collapse;
	}
	th {
		text-align: left;
		font-size: 8pt;
		text-transform: uppercase;
		letter-spacing: 0.5pt;
		color: #6b7280;
		border-bottom: 1.5pt solid #111827;
		padding: 6pt 6pt;
	}
	td {
		padding: 6pt;
		border-bottom: 0.5pt solid #e5e7eb;
	}
	.num {
		text-align: right;
		white-space: nowrap;
	}
	.date {
		white-space: nowrap;
		color: #4b5563;
	}
	.totals {
		margin: 12pt 0 0 auto;
		width: 45%;
	}
	.row {
		display: flex;
		justify-content: space-between;
		padding: 3pt 6pt;
	}
	.total {
		margin-top: 4pt;
		padding: 7pt 6pt;
		background: #eef2ff;
		color: #312e81;
		font-weight: bold;
		font-size: 12pt;
		border-radius: 4pt;
	}
	.note {
		margin-top: 22pt;
		font-size: 9pt;
		color: #4b5563;
	}
	.log {
		break-before: page;
	}
	.log table {
		margin-top: 10pt;
	}
	.log td {
		padding: 3.5pt 6pt;
	}
</style>
