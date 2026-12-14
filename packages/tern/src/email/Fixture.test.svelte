<script lang="ts">
	import { Button, Code, CodeInline, Column, Divider, Email, Heading, Image, Link, Row, Section, Spacer, Text } from './index.js';

	let { name, dark = true }: { name: string; dark?: boolean } = $props();
</script>

<Email subject="Welcome, {name}" preview="Your account is ready" lang="de" {dark}>
	<Section background="transparent" align="center" padding="0 0 16px">
		<Image src="https://example.com/logo.png" alt="Acme" width={120} height={32} align="center" />
	</Section>
	<Section>
		<Heading>Welcome, {name}!</Heading>
		<Text>Read the <Link href="https://example.com/docs">docs</Link> or run <CodeInline>acme init</CodeInline>.</Text>
		<Button href="https://example.com/confirm?t=1">Confirm your email</Button>
		<Code code={'acme init\n  --name demo'} />
		<Divider />
		<Row>
			<Column><Text>Left</Text></Column>
			<Column><Text>Right</Text></Column>
		</Row>
		<Row columns={3}>
			<Column span={2}><Text>Wide</Text></Column>
			<Column><Text>Narrow</Text></Column>
		</Row>
	</Section>
	<Spacer height={16} />
	<Section background="#fee2e2">
		<Text color="#991b1b">Alert</Text>
		<Text>On a colored background</Text>
	</Section>
	<Section background="transparent">
		<Text muted size={13} align="center">You get this because you signed up.</Text>
	</Section>
</Email>
