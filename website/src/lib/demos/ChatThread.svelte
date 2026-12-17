<script lang="ts">
	import { ChatThread, type ChatMessage } from '@ternkit/tern/ui';

	const ada = { id: 'ada', name: 'Ada' };
	const me = { id: 'me', name: 'You' };
	const now = Date.now();
	let messages = $state<ChatMessage[]>([
		{ id: 1, author: ada, text: 'The deploy to fra1 failed on the migration.', at: now - 26 * 3600e3 },
		{ id: 2, author: me, text: 'Looking at it.', at: now - 25.9 * 3600e3 },
		{ id: 3, author: ada, text: 'It passed after the retry.', at: now - 600e3 },
		{ id: 4, author: ada, text: 'Can you check the logs anyway?', at: now - 540e3 }
	]);
	let id = 5;
</script>

<div class="chat">
	<ChatThread
		{messages}
		me="me"
		label="Ada"
		onsend={(text) => messages.push({ id: id++, author: me, text, at: Date.now() })}
	/>
</div>

<style>
	.chat {
		height: 24rem;
		width: 100%;
		max-width: 32rem;
	}
</style>
