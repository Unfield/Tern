<script lang="ts">
	import { Button, Field, FieldRow, Input, Select } from '@ternkit/tern/ui';
</script>

<FieldRow class="row">
	<Field label="Email address">
		<Input type="email" placeholder="ada@example.com" />
	</Field>
	<Field label="Role">
		<Select>
			<option>Member</option>
			<option>Admin</option>
		</Select>
	</Field>
	<Button>Invite</Button>
</FieldRow>

<style>
	:global(.row) {
		width: 100%;
		max-width: 34rem;
	}
</style>
