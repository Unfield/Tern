<script lang="ts">
	import { Button, ChatThread, EmojiPicker, type ChatMessage } from '@ternkit/tern/ui';

	// The hard cases of a thread: text without spaces, a long URL, code, a
	// file's card, many reactions, a quote of a long message and a long name.
	// None of them may make the thread wider than its box.
	const me = { id: 'me', name: 'You' };
	const ada = { id: 'ada', name: 'Ada Augusta King, Countess of Lovelace, née Byron' };
	const grace = { id: 'grace', name: 'Grace Hopper' };
	const at = (min: number) => Date.now() - min * 60_000;
	const keys = ['👍', '❤️', '😂', '🎉', '😮', '🙏', '🚀', '👀', '🔥', '✅'];
	let messages = $state<ChatMessage[]>([
		{ id: 1, author: ada, text: 'Supercalifragilisticexpialidocious-and-then-some-more-text-without-a-single-space-in-it', at: at(40) },
		{ id: 2, author: grace, text: 'The build log is at https://ci.example.com/organizations/tern/projects/native/pipelines/12345/jobs/67890/artifacts/logs/full?download=true&format=plain', at: at(30) },
		{ id: 3, author: me, text: '```\nfunc main() { fmt.Println("a line of code that is much longer than the bubble is wide, to see it scroll") }\n```', at: at(20) },
		{ id: 4, author: grace, text: '📎 quarterly-report-final-version-2-reviewed-by-everyone-on-the-team.pdf', at: at(10) },
		{
			id: 5,
			author: ada,
			text: 'Reacting to everything.',
			at: at(6),
			reactions: keys.map((key, i) => ({ key, count: i + 1, mine: i === 0, by: 'Grace' }))
		},
		{ id: 6, author: me, text: 'Agreed. Let’s ship it after the review and keep an eye on the logs overnight.', replyTo: 2, at: at(2) }
	]);
	let hasNewer = $state(false);
	function react(m: ChatMessage, key: string) {
		const t = messages.find((x) => x.id === m.id);
		if (!t) return;
		const list = (t.reactions ??= []);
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
	}
	let next = 100;
	function send(text: string) {
		messages.push({ id: next++, author: me, text, at: Date.now() });
	}
</script>

<svelte:head><title>Chat edge cases · Tern UI</title></svelte:head>

{#snippet message(m: ChatMessage)}
	{#if m.text.startsWith('```')}
		<pre class="code"><code>{m.text.replace(/^```\n?|\n?```$/g, '')}</code></pre>
	{:else if m.text.startsWith('📎 ')}
		<span class="file">
			<svg aria-hidden="true" viewBox="0 0 24 24" width="20" height="20"><path d="M14 3.5H7.5a2 2 0 0 0-2 2v13a2 2 0 0 0 2 2h9a2 2 0 0 0 2-2V8M14 3.5 18.5 8M14 3.5V8h4.5" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linejoin="round" /></svg>
			<span class="name">{m.text.slice(3)}</span>
			<span class="size">2.4 MB</span>
		</span>
	{:else}
		<span class="text">{m.text}</span>
	{/if}
{/snippet}

<h1>Chat edge cases</h1>
<p class="muted">Long words, a long URL, code, a file, many reactions, a quote and a long name: the thread scrolls only up and down. On a phone it is edge to edge.</p>
<div class="toolbar tern-size-sm">
	<Button variant="secondary" aria-pressed={hasNewer} onclick={() => (hasNewer = !hasNewer)}>Show the Latest button</Button>
</div>
<div class="frame">
	<ChatThread {messages} {message} me="me" label="Edge cases" onsend={send} onreact={react} emoji={EmojiPicker} {hasNewer} onlatest={() => (hasNewer = false)} />
</div>

<style>
	.muted {
		color: var(--tern-muted);
	}
	.toolbar {
		margin-bottom: 0.75rem;
	}
	.frame {
		max-width: 40rem;
	}
	.frame :global(.tern-chat) {
		height: 34rem;
	}
	/* On a phone the thread goes from one edge of the screen to the other: out of the page's padding. */
	@media (max-width: 40rem) {
		.frame {
			margin-inline: -1rem;
		}
	}
	.code {
		margin: 0;
		font-size: 0.8125rem;
		white-space: pre;
	}
	.file {
		display: flex;
		align-items: center;
		gap: 0.5rem;
		min-width: 0;
	}
	.file svg {
		flex: none;
	}
	.file .name {
		min-width: 0;
		overflow: hidden;
		white-space: nowrap;
		text-overflow: ellipsis;
	}
	.file .size {
		flex: none;
		opacity: 0.75;
		font-size: 0.75rem;
	}
</style>
