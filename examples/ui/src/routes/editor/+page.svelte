<script lang="ts">
	import { Button, Field } from '@ternkit/tern/ui';
	import { CodeEditor, type EditorDiagnostic } from '@ternkit/tern/ui/editor';

	let config = $state(`{
  "deploy": {
    "production": { "provider": "acme", "build": "output" },
    "regions": ["fra", "hel"]
  }
}`);
	let posted = $state('');

	// A JSON parse error as a problem on its line, as a server's validation would return it.
	const problems = $derived.by((): EditorDiagnostic[] => {
		try {
			JSON.parse(config);
			return [];
		} catch (e) {
			const m = /line (\d+) column (\d+)/.exec(String(e));
			return [{ line: m ? Number(m[1]) : 1, column: m ? Number(m[2]) : undefined, message: 'This is not valid JSON.' }];
		}
	});

	const env = `# Production\nDATABASE_URL=postgres://db.internal/app\nLOG_LEVEL=info\nREGION=fra`;
	const sql = `select id, name, region\nfrom projects\nwhere region = 'fra'\norder by name;`;
</script>

<svelte:head><title>Code editor · Tern UI</title></svelte:head>

<h1>Code editor</h1>

<form
	method="post"
	onsubmit={(e) => {
		e.preventDefault();
		posted = String(new FormData(e.currentTarget).get('config'));
	}}
>
	<Field label="tern.json" name="config" description="The deployment settings, as JSON.">
		<CodeEditor bind:value={config} language="json" rows={10} diagnostics={problems} />
	</Field>
	<div class="actions"><Button type="submit">Save</Button></div>
</form>
{#if posted}<p data-testid="posted">Posted {posted.length} characters.</p>{/if}

<h2>Environment</h2>
<CodeEditor label="Environment file" value={env} language="env" rows={5} />

<h2>Read only</h2>
<CodeEditor label="Query" value={sql} language="sql" rows={5} readonly />

<style>
	h2 {
		margin-top: 2rem;
	}
	.actions {
		margin-top: 0.75rem;
	}
</style>
