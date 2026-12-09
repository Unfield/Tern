<script lang="ts">
	import { Button, Checkbox, Field, Form, Input, Select } from '@ternkit/tern/ui';
</script>

<Form class="demo-form" method="get">
	<Field label="Project name" name="name" description="Lowercase letters, digits and dashes." required>
		<Input pattern="[a-z0-9-]+" required />
	</Field>
	<Field label="Repository" name="repo">
		<Input placeholder="git@example.com:team/app.git" />
	</Field>
	<Field label="Region" name="region">
		<Select
			placeholder="Choose a region"
			options={[
				{ value: 'fra', label: 'Frankfurt' },
				{ value: 'iad', label: 'Ashburn' },
				{ value: 'sin', label: 'Singapore' }
			]}
		/>
	</Field>
	<Checkbox name="previews" checked>Preview deployments</Checkbox>
	<Button type="submit">Create project</Button>
</Form>

<style>
	:global(.demo-form) {
		max-width: 22rem;
		width: 100%;
	}
</style>
