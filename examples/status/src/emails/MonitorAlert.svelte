<script module lang="ts">
	// Props for the preview at /__tern/emails/MonitorAlert under tern dev.
	export const preview = {
		name: 'API',
		target: 'https://api.example.com/health',
		status: 'down',
		message: 'HTTP 503, expected 200-399',
		at: '2026-11-10T09:30:00Z',
		downtime: '',
		statusPage: 'https://status.example.com'
	};
</script>

<script lang="ts">
	import { Button, Email, Heading, Link, Section, Text } from '@ternkit/tern/email';

	let {
		name,
		target,
		status,
		message,
		at,
		downtime,
		statusPage
	}: { name: string; target: string; status: string; message: string; at: string; downtime: string; statusPage: string } = $props();
	const down = $derived(status === 'down');
</script>

<Email
	subject={down ? `🔴 ${name} is down` : `🟢 ${name} is back up`}
	preview={down ? `${target}: ${message}` : `${target} answers again${downtime ? ` after ${downtime}` : ''}.`}
	width={520}
>
	<Section>
		<!-- Colors that read on white and in dark mode. -->
		<Text size={13} weight={700} color={down ? '#dc2626' : '#16a34a'} margin="0 0 4px">{down ? 'DOWN' : 'UP'}</Text>
		<Heading size={22}>{name} {down ? 'is down' : 'is back up'}</Heading>
		<Text>
			{#if down}
				Our checks of <Link href={target}>{target}</Link> failed: <strong>{message}</strong>.
			{:else}
				<Link href={target}>{target}</Link> answers again{downtime ? ` after ${downtime}` : ''}.
			{/if}
		</Text>
		<Text muted size={13}>{at}</Text>
		<Button href={statusPage}>Open the status page</Button>
	</Section>
	<Section background="transparent" padding="8px 24px">
		<Text muted size={13} align="center" margin="0">You get this because this address is a notification channel of the status page.</Text>
	</Section>
</Email>
