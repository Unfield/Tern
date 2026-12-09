<script lang="ts">
	import {
		Card,
		CodeBlock,
		CopyButton,
		Diff,
		Field,
		FileUpload,
		KeyValueEditor,
		LogViewer,
		NumberInput,
		StatusDot,
		TagsInput,
		Timeline,
		Tree,
		type KeyValue,
		type LogLine,
		type TimelineStep,
		type TreeItem
	} from '@ternkit/tern/ui';

	const goCode = `package main

import "github.com/Unfield/Tern/kit"

// Access lets everyone see the page.
var Access = kit.Public

func Load(c *kit.Ctx) (Data, error) {
	items, err := store.List(c, 20)
	return Data{Items: items}, err
}`;

	const before = `{
  "name": "web",
  "build": "output",
  "goos": "linux",
  "regions": ["fra"]
}`;
	const after = `{
  "name": "web",
  "build": "output",
  "goos": "linux",
  "goarch": "arm64",
  "regions": ["fra", "hel"]
}`;

	const steps: TimelineStep[] = [
		{ title: 'Queued', status: 'done', meta: '0s' },
		{ title: 'Build', description: 'go tool tern build -out', status: 'done', meta: '38s' },
		{ title: 'Upload', status: 'current', meta: '4s' },
		{ title: 'Health check', status: 'pending' },
		{ title: 'Promote', status: 'pending' }
	];

	const files: TreeItem[] = [
		{
			id: 'src',
			label: 'src',
			children: [
				{
					id: 'routes',
					label: 'routes',
					children: [
						{ id: 'layout', label: '+layout.svelte', meta: '1.2 KB' },
						{ id: 'page', label: '+page.svelte', meta: '3.4 KB' },
						{ id: 'server', label: 'page.server.go', meta: '900 B' }
					]
				},
				{ id: 'app', label: 'app.html', meta: '400 B' }
			]
		},
		{ id: 'gomod', label: 'go.mod', meta: '1.1 KB' },
		{ id: 'tern', label: 'tern.json', meta: '210 B' }
	];
	let file = $state<string | null>('page');
	let open = $state(['src', 'routes']);

	let env = $state<KeyValue[]>([
		{ key: 'DATABASE_URL', value: 'postgres://app@db/app' },
		{ key: 'SESSION_SECRET', value: 'not-a-real-secret' }
	]);
	let domains = $state(['example.com', 'www.example.com']);
	let replicas = $state<number | null>(2);
	let memory = $state<number | null>(512);

	const start = [
		'\x1b[2m$\x1b[0m go tool tern build -out .tern/deploy/production',
		'\x1b[36mvite\x1b[0m v8.4.1 \x1b[32mbuilding for production...\x1b[0m',
		'\x1b[32m✓\x1b[0m 214 modules transformed.',
		'\x1b[2m.tern/output/client/\x1b[0m\x1b[36massets/app-4f2a.js\x1b[0m  \x1b[1m48.2 kB\x1b[0m │ gzip: 17.9 kB',
		'\x1b[33mwarning\x1b[0m: large chunk (512 kB); consider splitting it',
		'\x1b[32m✓\x1b[0m built in 3.82s',
		'go build -trimpath -ldflags=-s -o build/app .'
	];
	let lines = $state<(string | LogLine)[]>([
		...start,
		...Array.from({ length: 300 }, (_, i): LogLine => ({ text: `GET /items?page=${(i % 12) + 1} 200 ${(i * 7) % 40}ms`, time: `14:02:${String(i % 60).padStart(2, '0')}`, level: i % 41 === 40 ? 'error' : i % 17 === 16 ? 'warn' : 'info' }))
	]);
	let streaming = $state(false);
	$effect(() => {
		if (!streaming) return;
		let n = 0;
		const t = setInterval(() => {
			n++;
			lines.push({ text: `\x1b[32mGET\x1b[0m /health 200 ${n % 9}ms`, time: new Date().toTimeString().slice(0, 8), level: 'info' });
		}, 400);
		return () => clearInterval(t);
	});
</script>

<svelte:head><title>Developer tools · Tern UI</title></svelte:head>

<h1>Developer tools</h1>
<p class="lead">Components for dashboards that show developers their own systems: code, logs, deployments, files and settings.</p>

<section aria-labelledby="code">
	<h2 id="code">Code</h2>
	<div class="stack">
		<CodeBlock code={goCode} language="go" title="src/routes/items/page.server.go" lineNumbers marked="9-10" />
		<CodeBlock code="go tool tern deploy production -preview" language="sh" />
		<div class="row">
			<code class="inline">tern_live_4f2a9c</code>
			<CopyButton text="tern_live_4f2a9c" label="Copy the token" />
			<CopyButton text="https://example.com" label="Copy URL" showLabel />
		</div>
	</div>
</section>

<section aria-labelledby="changes">
	<h2 id="changes">Changes</h2>
	<Diff {before} {after} language="json" title="tern.json" />
</section>

<section aria-labelledby="status">
	<h2 id="status">Status</h2>
	<div class="row">
		<StatusDot tone="success" label="Ready" />
		<StatusDot tone="accent" label="Building" pulse />
		<StatusDot tone="warning" label="Degraded" />
		<StatusDot tone="danger" label="Failed" />
		<StatusDot tone="neutral" label="Queued" />
	</div>
	<div class="grid">
		<Card>
			<Timeline label="Deployment steps" {steps} />
		</Card>
		<Card>
			<Timeline label="Release" horizontal steps={[{ title: 'Build', status: 'done' }, { title: 'Test', status: 'error' }, { title: 'Ship', status: 'skipped' }]} />
		</Card>
	</div>
</section>

<section aria-labelledby="logs">
	<h2 id="logs">Logs</h2>
	<LogViewer title="Build output" {lines} height="18rem" />
	<div class="row">
		<button type="button" class="link" aria-pressed={streaming} onclick={() => (streaming = !streaming)}>{streaming ? 'Stop streaming' : 'Stream new lines'}</button>
		<span class="muted">{lines.length} lines</span>
	</div>
</section>

<section aria-labelledby="files">
	<h2 id="files">Files</h2>
	<div class="grid">
		<Card>
			<Tree label="Project files" items={files} bind:selected={file} bind:expanded={open} />
		</Card>
		<p class="muted">Chosen: <strong data-testid="file">{file ?? 'nothing'}</strong></p>
	</div>
</section>

<section aria-labelledby="settings">
	<h2 id="settings">Settings</h2>
	<form class="settings" method="POST" enctype="multipart/form-data" onsubmit={(e) => e.preventDefault()}>
		<KeyValueEditor label="Environment variables" name="env" masked bind:value={env} />
		<Field label="Domains" description="Press Enter or comma after each one.">
			<TagsInput name="domains" bind:value={domains} placeholder="Add a domain" />
		</Field>
		<div class="grid">
			<Field label="Replicas"><NumberInput bind:value={replicas} min={1} max={10} /></Field>
			<Field label="Memory in MB"><NumberInput bind:value={memory} min={128} max={4096} step={128} unit="MB" /></Field>
		</div>
		<Field label="Static files" name="static">
			<FileUpload multiple accept="image/*,.pdf,.txt" maxSize={5 * 1024 * 1024} hint="Images, PDF or text, up to 5 MB each" />
		</Field>
	</form>
	<p class="muted" data-testid="summary">{env.length} variables, {domains.length} domains, {replicas} replicas</p>
</section>

<style>
	.lead,
	.muted {
		color: var(--tern-muted);
	}
	section {
		margin-top: 2.5rem;
	}
	.stack,
	.settings {
		display: grid;
		gap: 1.25rem;
	}
	.grid {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(min(16rem, 100%), 1fr));
		gap: 1.25rem;
		margin-top: 1rem;
	}
	.row {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 1rem;
		margin-top: 1rem;
	}
	.inline {
		padding: 0.2rem 0.45rem;
		border-radius: 6px;
		background: var(--tern-surface-2);
		font-family: var(--tern-font-mono);
		font-size: 0.8125rem;
	}
	.link {
		border: 0;
		background: none;
		padding: 0;
		color: var(--tern-accent);
		font: inherit;
		font-weight: 550;
		cursor: pointer;
		text-decoration: underline;
	}
</style>
