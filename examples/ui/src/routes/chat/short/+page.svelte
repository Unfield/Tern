<script lang="ts">
	import { page } from '@ternkit/tern';
	import { ChatThread, type ChatMessage } from '@ternkit/tern/ui';

	// A short thread that says it has older messages, as a chat app's room
	// right after sign-in: the loader resolves at once, often with nothing
	// new, such as while the app is still syncing. The list must not call it
	// again and again then, which would leave the page no time for anything.
	// With ?hang the loader never settles, as an app's that drops a load
	// when the reader leaves the room: the spinner must go with the room,
	// and the next room's loads must run.
	const hang = page.url.searchParams.has('hang');
	const ada = { id: 'ada', name: 'Ada Lovelace' };
	const grace = { id: 'grace', name: 'Grace Hopper' };
	let messages = $state<ChatMessage[]>([
		{ id: 1, author: ada, text: 'First of three.', at: Date.now() - 120_000 },
		{ id: 2, author: ada, text: 'Second of three.', at: Date.now() - 60_000 },
		{ id: 3, author: ada, text: 'Third of three.', at: Date.now() }
	]);
	let calls = $state(0);
	let next = $state(0);
	let room = $state('Ada');
	async function older() {
		calls++;
		if (hang && room === 'Ada') return new Promise(() => {});
		if (room !== 'Ada') return;
		// Every third call brings one older message; the rest bring nothing.
		if (calls % 3 === 0 && next > -2) {
			next--;
			messages = [{ id: next, author: ada, text: `Older ${-next}.`, at: Date.now() - 600_000 }, ...messages];
		}
	}
	function other() {
		room = 'Grace';
		messages = [
			{ id: 'g1', author: grace, text: 'Grace’s room.', at: Date.now() - 60_000 },
			{ id: 'g2', author: grace, text: 'Nothing older here.', at: Date.now() }
		];
	}
</script>

<p data-testid="calls">{calls}</p>
<button type="button" onclick={other}>Open Grace’s room</button>
<div style="height: 30rem; display: flex; flex-direction: column">
	<ChatThread {messages} label="Short" onloadolder={older} hasOlder={room === 'Ada' ? next > -2 : true} />
</div>
