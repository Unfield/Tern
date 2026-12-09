<script lang="ts">
	import { Timeline, type TimelineStep } from '@ternkit/tern/ui';

	const steps: TimelineStep[] = [
		{ title: 'Queued', status: 'done', meta: '0s' },
		{ title: 'Build', description: 'go tool tern build -out', status: 'done', meta: '38s' },
		{ title: 'Upload', status: 'current', meta: '4s' },
		{ title: 'Health check', status: 'pending' },
		{ title: 'Promote to production', status: 'pending' }
	];
</script>

<Timeline label="Deployment steps" {steps} />
