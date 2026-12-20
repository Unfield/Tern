<script lang="ts">
	import { ChatThread, type ChatMessage } from '@ternkit/tern/ui';

	// A short thread that says it has older messages, as a chat app's room
	// right after sign-in: the loader resolves at once, often with nothing
	// new, such as while the app is still syncing. The list must not call it
	// again and again then, which would leave the page no time for anything.
	const ada = { id: 'ada', name: 'Ada Lovelace' };
	let messages = $state<ChatMessage[]>([
		{ id: 1, author: ada, text: 'First of three.', at: Date.now() - 120_000 },
		{ id: 2, author: ada, text: 'Second of three.', at: Date.now() - 60_000 },
		{ id: 3, author: ada, text: 'Third of three.', at: Date.now() }
	]);
	let calls = $state(0);
	let next = $state(0);
	async function older() {
		calls++;
		// Every third call brings one older message; the rest bring nothing.
		if (calls % 3 === 0 && next > -2) {
			next--;
			messages = [{ id: next, author: ada, text: `Older ${-next}.`, at: Date.now() - 600_000 }, ...messages];
		}
	}
</script>

<p data-testid="calls">{calls}</p>
<div style="height: 30rem; display: flex; flex-direction: column">
	<ChatThread {messages} label="Short" onloadolder={older} hasOlder={next > -2} />
</div>
