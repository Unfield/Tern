<script lang="ts">
	import { JsonViewer, Snippet, Terminal, TraceWaterfall, type TraceSpan } from '@ternkit/tern/ui';

	const response = {
		id: 'dep_4f2a9c',
		status: 'ready',
		'created at': '2026-12-01T14:02:11Z',
		replicas: 2,
		preview: false,
		domain: null,
		build: { duration: 38.2, cache: { hit: true, size: 48213 }, steps: ['install', 'vite build', 'go build'] },
		items: Array.from({ length: 150 }, (_, i) => ({ id: i + 1, name: `item ${i + 1}`, price: (i * 7) % 40 }))
	};

	const spans: TraceSpan[] = [
		{ id: 'root', name: 'GET /items', service: 'web', start: 0, duration: 120, attributes: { 'http.method': 'GET', 'http.route': '/items', 'http.status_code': 200 } },
		{ id: 'auth', parentId: 'root', name: 'session.Load', service: 'web', start: 2, duration: 6 },
		{ id: 'api', parentId: 'root', name: 'items.List', service: 'api', start: 9, duration: 84, attributes: { 'items.limit': 20, 'items.cached': false } },
		{ id: 'cache', parentId: 'api', name: 'GET items:list', service: 'redis', start: 10, duration: 2, attributes: { 'db.system': 'redis', hit: false } },
		{ id: 'db', parentId: 'api', name: 'SELECT items', service: 'postgres', start: 13, duration: 42, status: 'error', attributes: { 'db.system': 'postgresql', 'db.statement': 'SELECT * FROM items LIMIT $1', error: 'canceling statement due to statement timeout' } },
		{ id: 'retry', parentId: 'api', name: 'SELECT items (retry)', service: 'postgres', start: 57, duration: 31, attributes: { 'db.system': 'postgresql', rows: 20 } },
		{ id: 'render', parentId: 'root', name: 'render', service: 'web', start: 95, duration: 23 }
	];
	let span = $state<string | null>(null);

	const install = [
		{ label: 'pnpm', code: 'pnpm add @ternkit/tern' },
		{ label: 'npm', code: 'npm install @ternkit/tern' },
		{ label: 'bun', code: 'bun add @ternkit/tern' }
	];
	const create = [
		{ label: 'pnpm', code: 'pnpm create tern my-app' },
		{ label: 'npm', code: 'npm create tern@latest my-app' },
		{ label: 'bun', code: 'bun create tern my-app' }
	];

	let cancelled = $state(0);
	const wait = (ms: number) => new Promise((r) => setTimeout(r, ms));

	async function* build() {
		yield '\x1b[36mvite\x1b[0m building for production...';
		for (const n of [64, 128, 214]) {
			await wait(150);
			yield `\x1b[2m${n} modules transformed\x1b[0m`;
		}
		await wait(150);
		yield '\x1b[32m✓\x1b[0m built in 0.6s';
	}

	async function* watch() {
		for (let n = 1; ; n++) {
			await wait(200);
			yield `\x1b[32mGET\x1b[0m /health 200 ${n % 9}ms`;
		}
	}

	function run(command: string) {
		const [cmd = '', ...args] = command.trim().split(/\s+/);
		switch (cmd) {
			case 'help':
				return ['Commands: help, echo, date, build, watch, fail', 'Ctrl+C stops a command, Ctrl+L clears.'];
			case 'echo':
				return args.join(' ');
			case 'date':
				return wait(300).then(() => '2026-12-01T14:02:11Z');
			case 'build':
				return build();
			case 'watch':
				return watch();
			case 'fail':
				return Promise.reject(new Error('fail: something went wrong'));
			default:
				return `\x1b[31m${cmd}: command not found\x1b[0m`;
		}
	}
</script>

<svelte:head><title>Inspect · Tern UI</title></svelte:head>

<h1>Inspect</h1>
<p class="lead">Components for looking inside a running system: data, traces and commands.</p>

<section aria-labelledby="json">
	<h2 id="json">JSON</h2>
	<JsonViewer label="Deployment" value={response} expandDepth={2} maxHeight="24rem" />
</section>

<section aria-labelledby="trace">
	<h2 id="trace">Trace</h2>
	<TraceWaterfall label="Trace of GET /items" {spans} bind:selected={span} />
	<p class="muted">Chosen: <strong data-testid="span">{span ?? 'nothing'}</strong></p>
</section>

<section aria-labelledby="snippets">
	<h2 id="snippets">Snippets</h2>
	<div class="stack">
		<Snippet variants={install} label="Package manager" />
		<Snippet variants={create} label="Package manager" />
		<Snippet code="go tool tern deploy production -preview -region fra -region hel -env DATABASE_URL=postgres://app@db/app -env SESSION_SECRET=not-a-real-secret" />
	</div>
</section>

<section aria-labelledby="terminal">
	<h2 id="terminal">Terminal</h2>
	<Terminal label="Console" lines={['Type \x1b[1mhelp\x1b[0m to see the commands.']} oncommand={run} oncancel={() => cancelled++} height="16rem" />
	<p class="muted">Cancelled: <strong data-testid="cancelled">{cancelled}</strong></p>
</section>

<style>
	.lead,
	.muted {
		color: var(--tern-muted);
	}
	section {
		margin-top: 2.5rem;
	}
	.stack {
		display: grid;
		gap: 1rem;
	}
</style>
