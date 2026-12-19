<script lang="ts">
	import { ChatThread, type ChatMessage } from '@ternkit/tern/ui';

	const ada = { id: 'ada', name: 'Ada' };
	const me = { id: 'me', name: 'You' };
	const now = Date.now();
	let messages = $state<ChatMessage[]>([
		{ id: 1, author: ada, text: 'The deploy to fra1 failed on the migration.', at: now - 26 * 3600e3 },
		{ id: 2, author: me, text: 'Looking at it.', at: now - 25.9 * 3600e3 },
		{ id: 3, author: ada, text: 'It passed after the retry.', at: now - 600e3, reactions: [{ key: '🎉', count: 1 }] },
		{ id: 4, author: ada, text: 'Can you check the logs anyway?', at: now - 540e3, replyTo: 1 }
	]);
	let id = 5;
</script>

<div class="chat">
	<ChatThread
		{messages}
		me="me"
		label="Ada"
		reads={[{ author: ada, message: 4 }]}
		onsend={(text, { replyTo }) => messages.push({ id: id++, author: me, text, at: Date.now(), replyTo: replyTo?.id })}
		onreact={(m, key) => {
			const list = (m.reactions ??= []);
			const r = list.find((x) => x.key === key);
			if (!r) list.push({ key, count: 1, mine: true });
			else if (r.mine) {
				r.count--;
				r.mine = false;
				if (!r.count) list.splice(list.indexOf(r), 1);
			} else {
				r.count++;
				r.mine = true;
			}
		}}
	/>
</div>

<style>
	.chat {
		height: 24rem;
		width: 100%;
		max-width: 32rem;
	}
</style>
