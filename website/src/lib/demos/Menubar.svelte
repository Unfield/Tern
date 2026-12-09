<script lang="ts">
	import { Menubar, toast, type MenuItem } from '@ternkit/tern/ui';

	let region = $state('fra');

	const project: MenuItem[] = [
		{ label: 'New project', shortcut: '⌘N', onselect: () => toast('New project') },
		{ label: 'Import repository…', onselect: () => toast('Import') },
		{ separator: true },
		{ label: 'Archive', disabled: true }
	];
	const deploy: MenuItem[] = [
		{ label: 'Redeploy', shortcut: '⌘R', onselect: () => toast('Redeploy started') },
		{ label: 'Roll back', onselect: () => toast.warning('Rolled back') }
	];
	const regions: MenuItem[] = $derived(
		[
			{ id: 'fra', label: 'Frankfurt' },
			{ id: 'iad', label: 'Virginia' },
			{ id: 'sin', label: 'Singapore' }
		].map((r): MenuItem => ({ label: r.label, type: 'radio', checked: region === r.id, onselect: () => (region = r.id) }))
	);
</script>

<Menubar
	label="Project"
	menus={[
		{ label: 'Project', items: project },
		{ label: 'Deploy', items: deploy },
		{ label: 'Region', items: regions }
	]}
/>
