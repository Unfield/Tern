<script lang="ts">
	import { NavigationMenu } from '@ternkit/tern/ui';
</script>

<NavigationMenu
	label="Product"
	items={[
		{
			label: 'Platform',
			items: [
				{ label: 'Deployments', href: '#deployments', description: 'Zero-downtime releases on every push.' },
				{ label: 'Domains', href: '#domains', description: 'Custom domains with automatic certificates.' },
				{ label: 'Regions', href: '#regions', description: 'Run close to your users.' }
			]
		},
		{ label: 'Docs', href: '#docs' },
		{ label: 'Pricing', href: '#pricing' }
	]}
/>
