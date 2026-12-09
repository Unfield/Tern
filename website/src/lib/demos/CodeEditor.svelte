<script lang="ts">
	import { Field } from '@ternkit/tern/ui';
	import { CodeEditor, type EditorDiagnostic } from '@ternkit/tern/ui/editor';

	let config = $state(`# tern.yaml
deploy:
  production:
    provider: acme
    regions: [fra, hel]
  preview:
    branches: "*"
`);

	// Tabs in YAML are an error; a server's validation would return the same.
	const problems = $derived(
		config.split('\n').flatMap((line, i): EditorDiagnostic[] => (line.includes('\t') ? [{ line: i + 1, column: line.indexOf('\t') + 1, message: 'YAML does not allow tabs for indentation.' }] : []))
	);
</script>

<Field label="Deployment settings" description="Press Tab to indent; Escape, then Tab, moves on.">
	<CodeEditor bind:value={config} language="yaml" rows={9} diagnostics={problems} />
</Field>
