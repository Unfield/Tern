<script lang="ts">
	import { LogViewer, type LogLine } from '@ternkit/tern/ui';

	let lines = $state<(string | LogLine)[]>([
		'\x1b[2m$\x1b[0m go tool tern build',
		'\x1b[36mvite\x1b[0m v8.4.1 \x1b[32mbuilding for production...\x1b[0m',
		'\x1b[32m✓\x1b[0m 214 modules transformed.',
		'\x1b[33mwarning\x1b[0m: large chunk (512 kB); consider splitting it',
		'\x1b[32m✓\x1b[0m built in 3.82s',
		...Array.from({ length: 200 }, (_, i): LogLine => ({ text: `GET /items?page=${(i % 9) + 1} 200 ${(i * 7) % 40}ms`, time: `14:02:${String(i % 60).padStart(2, '0')}` }))
	]);

	$effect(() => {
		const timer = setInterval(() => lines.push({ text: '\x1b[32mGET\x1b[0m /health 200 2ms', time: new Date().toTimeString().slice(0, 8) }), 1500);
		return () => clearInterval(timer);
	});
</script>

<LogViewer title="Build output" level={2} {lines} height="16rem" />
