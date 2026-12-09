<script lang="ts">
	import { AlertDialog, Button, Field, Input, toast } from '@ternkit/tern/ui';

	let open = $state(false);
	let typed = $state('');
</script>

<Button variant="danger" onclick={() => (open = true)}>Delete project</Button>

<AlertDialog
	bind:open
	title="Delete the project web-app?"
	description="Its deployments, domains and logs are removed. This can't be undone."
	confirmLabel="Delete"
	danger
	confirmDisabled={typed !== 'web-app'}
	onconfirm={() => {
		typed = '';
		toast.success('Project deleted');
	}}
>
	<Field label="Type web-app to confirm"><Input bind:value={typed} autocomplete="off" /></Field>
</AlertDialog>
