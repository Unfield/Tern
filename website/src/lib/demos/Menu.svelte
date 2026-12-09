<script lang="ts">
	import { Menu, toast, type MenuItem } from '@ternkit/tern/ui';

	let autoDeploy = $state(true);

	const items: MenuItem[] = $derived([
		{ label: 'Redeploy', shortcut: '⌘R', onselect: () => toast('Redeploy started') },
		{ label: 'View logs', onselect: () => toast('Opening logs') },
		{ label: 'Promote to', items: [{ label: 'Staging', onselect: () => toast('Promoted to staging') }, { label: 'Production', onselect: () => toast.success('Promoted to production') }] },
		{ separator: true },
		{ label: 'Auto-deploy', type: 'checkbox', checked: autoDeploy, onselect: () => (autoDeploy = !autoDeploy) },
		{ separator: true },
		{ label: 'Delete project', danger: true, onselect: () => toast.error('Project deleted') }
	]);
</script>

<Menu {items}>Project actions</Menu>
