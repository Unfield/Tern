<script lang="ts">
	import { Table } from '@ternkit/tern/ui';

	const deployments = [
		{ id: 'dpl_8f2a', branch: 'main', status: 'Ready', age: '2 min ago' },
		{ id: 'dpl_7c19', branch: 'fix/login', status: 'Building', age: '6 min ago' },
		{ id: 'dpl_6b04', branch: 'main', status: 'Failed', age: '1 h ago' }
	];
</script>

<Table
	caption="Recent deployments"
	rows={deployments}
	key={(d) => d.id}
	columns={[
		{ key: 'id', header: 'Deployment' },
		{ key: 'branch', header: 'Branch' },
		{ key: 'status', header: 'Status' },
		{ key: 'age', header: 'Created', align: 'end' }
	]}
/>
