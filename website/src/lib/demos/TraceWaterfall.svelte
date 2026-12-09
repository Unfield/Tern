<script lang="ts">
	import { TraceWaterfall, type TraceSpan } from '@ternkit/tern/ui';

	const spans: TraceSpan[] = [
		{ id: 'root', name: 'GET /items', service: 'web', start: 0, duration: 120, attributes: { 'http.method': 'GET', 'http.route': '/items', 'http.status_code': 200 } },
		{ id: 'auth', parentId: 'root', name: 'session.Load', service: 'web', start: 2, duration: 6 },
		{ id: 'api', parentId: 'root', name: 'items.List', service: 'api', start: 9, duration: 84, attributes: { 'items.limit': 20 } },
		{ id: 'cache', parentId: 'api', name: 'GET items:list', service: 'redis', start: 10, duration: 2, attributes: { hit: false } },
		{ id: 'db', parentId: 'api', name: 'SELECT items', service: 'postgres', start: 13, duration: 42, status: 'error', attributes: { 'db.statement': 'SELECT * FROM items LIMIT $1', error: 'statement timeout' } },
		{ id: 'retry', parentId: 'api', name: 'SELECT items (retry)', service: 'postgres', start: 57, duration: 31, attributes: { rows: 20 } },
		{ id: 'render', parentId: 'root', name: 'render', service: 'web', start: 95, duration: 23 }
	];
	let selected = $state<string | null>('db');
</script>

<TraceWaterfall label="Trace of GET /items" {spans} bind:selected />
