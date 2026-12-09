<script lang="ts">
	import { Button, Page, Section } from '@ternkit/tern/ui';
</script>

<div class="frame">
	<Page title="Settings" lead="How the web project builds and where it is served." crumbs={[{ label: 'Projects', href: '#' }, { label: 'web', href: '#' }]} width="narrow">
		{#snippet actions()}
			<Button variant="secondary" size="sm">Visit</Button>
		{/snippet}
		<Section title="General" description="Shown to your team." level={2}>
			<p>The project's name, region and build settings.</p>
		</Section>
		<Section title="Domains" level={2}>
			<p>Where the project is served.</p>
		</Section>
	</Page>
</div>

<style>
	/* The demo's page sits in a box; in an app it fills the content area. */
	.frame {
		border: 1px dashed var(--tern-border-strong);
		border-radius: var(--tern-radius);
		background: var(--tern-bg);
	}
	.frame :global(.tern-page) {
		padding: 1.25rem 1rem 1.5rem;
	}
</style>
