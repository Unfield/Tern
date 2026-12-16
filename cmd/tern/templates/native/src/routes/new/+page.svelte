<script lang="ts">
	import { Button, Field, Form, Input, Textarea } from '@ternkit/tern/ui';
	import type { PageProps } from './$types';
	import { forms } from './$forms';

	let { form }: PageProps = $props();
	let submitting = $state(false);
</script>

<svelte:head>
	<title>New note</title>
</svelte:head>

<h1>New note</h1>

<Form rules={forms.default} {form} bind:submitting>
	<Field label="Title" name="title"><Input autocomplete="off" /></Field>
	<Field label="Note" name="body"><Textarea rows={5} /></Field>
	<Button type="submit" loading={submitting}>Save note</Button>
</Form>

<style>
	h1 {
		margin: 0 0 1rem;
	}
</style>
