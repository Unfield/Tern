<script lang="ts">
	import { Terminal } from '@ternkit/tern/ui';

	const wait = (ms: number) => new Promise((r) => setTimeout(r, ms));

	async function* build() {
		yield '\x1b[36mvite\x1b[0m building for production...';
		for (const n of [64, 128, 214]) {
			await wait(250);
			yield `\x1b[2m${n} modules transformed\x1b[0m`;
		}
		await wait(250);
		yield '\x1b[32m✓\x1b[0m built in 1.0s';
	}

	function run(command: string) {
		const [cmd = '', ...args] = command.trim().split(/\s+/);
		if (cmd === 'help') return ['Commands: help, echo, date, build', 'ArrowUp for history, Ctrl+C stops a command, Ctrl+L clears.'];
		if (cmd === 'echo') return args.join(' ');
		if (cmd === 'date') return wait(300).then(() => new Date().toISOString());
		if (cmd === 'build') return build();
		return `\x1b[31m${cmd}: command not found\x1b[0m`;
	}
</script>

<Terminal lines={['Type \x1b[1mhelp\x1b[0m to see the commands.']} oncommand={run} height="16rem" />
