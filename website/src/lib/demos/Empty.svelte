<script lang="ts">
	import { Button, Empty } from '@ternkit/tern/ui';
</script>

<Empty title="No deployments yet" description="Push to main and your first deployment shows up here." level={2}>
	{#snippet actions()}<Button>Connect a repository</Button>{/snippet}
</Empty>
