<script lang="ts">
	import { Tree, type TreeItem } from '@ternkit/tern/ui';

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
				}
			]
		},
		{ id: 'gomod', label: 'go.mod', meta: '1.1 KB' },
		{ id: 'tern', label: 'tern.json', meta: '210 B' }
	];
	let selected = $state<string | null>('page');
	let expanded = $state(['src', 'routes']);
</script>

<Tree label="Project files" items={files} bind:selected bind:expanded />
