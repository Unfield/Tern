<script lang="ts">
	import { JsonViewer } from '@ternkit/tern/ui';

	const deployment = {
		id: 'dep_4f2a9c',
		status: 'ready',
		'created at': '2026-12-01T14:02:11Z',
		replicas: 2,
		preview: false,
		domain: null,
		build: { duration: 38.2, cache: { hit: true, size: 48213 }, steps: ['install', 'vite build', 'go build'] },
		regions: Array.from({ length: 120 }, (_, i) => ({ id: i + 1, name: `region-${i + 1}` }))
	};
</script>

<JsonViewer label="Deployment" value={deployment} expandDepth={2} maxHeight="22rem" />
