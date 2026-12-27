<script lang="ts">
	import { Avatar, Button, ChatThread, Composer, EmojiPicker, Input, VirtualList, toast, type ChatAuthor, type ChatMessage, type ChatRead, type ComposerQuote, type ComposerTrigger } from '@ternkit/tern/ui';

	// People, channels and emoji for the composers' suggestions.
	const me: ChatAuthor = { id: 'me', name: 'You' };
	const ada: ChatAuthor = { id: 'ada', name: 'Ada Lovelace' };
	const grace: ChatAuthor = { id: 'grace', name: 'Grace Hopper' };
	const linus: ChatAuthor = { id: 'linus', name: 'Linus Torvalds' };
	const people = [ada, grace, linus, { id: 'margaret', name: 'Margaret Hamilton' }, { id: 'barbara', name: 'Barbara Liskov' }];
	const channels = ['deploys', 'design', 'general', 'incidents', 'releases'];
	const emoji: [string, string][] = [
		['tada', '🎉'],
		['thumbsup', '👍'],
		['rocket', '🚀'],
		['eyes', '👀'],
		['heart', '❤️'],
		['fire', '🔥'],
		['thinking', '🤔'],
		['wave', '👋']
	];
	const triggers: ComposerTrigger[] = [
		{
			char: '@',
			// People come from the server in an app: a Promise works as well as a list.
			search: (q: string) => new Promise<ChatAuthor[]>((r) => setTimeout(() => r(people.filter((p) => p.name.toLowerCase().includes(q.toLowerCase()))), 120)),
			label: (p: ChatAuthor) => p.name,
			insert: (p: ChatAuthor) => `@${p.name.split(' ')[0]}`,
			item: person
		},
		{ char: '#', search: (q: string) => channels.filter((c) => c.startsWith(q.toLowerCase())), label: (c: string) => `#${c}`, insert: (c: string) => `#${c}` },
		{ char: ':', minLength: 1, search: (q: string) => emoji.filter(([n]) => n.startsWith(q.toLowerCase())), label: ([n, e]: [string, string]) => `${e} :${n}:`, insert: ([, e]: [string, string]) => e }
	];

	// A long conversation: the thread loads it a page at a time as you
	// scroll up, and loads the messages around one it jumps to.
	// Just after midnight, the conversation ended the evening before, so that
	// its last messages are always of one day.
	const now = Date.now();
	const day = new Date(now).setHours(0, 0, 0, 0);
	const end = now - day < 30 * 60_000 ? day - 1 : now;
	const ago = (min: number) => end - min * 60_000;
	const lines = [
		'Morning! The canary looks healthy.',
		'p99 is down to 41 ms after the cache change. The flame graph shows the time going into JSON encoding now, which we can look at next week.',
		'Nice. Ship it?',
		'Can you share the trace?',
		'Here it is. The slow part is the second query, the one that joins the audit log.',
		'Let’s talk about it at standup.',
		'👍',
		'I moved the migration to the release branch, so it goes out with the rest. Rolling back is one command if it misbehaves: the old column stays until next week.',
		'Thanks!',
		'Who is on call tonight?'
	];
	const authors = [ada, grace, me, linus];
	const total = 160;
	// A message the app's snippet draws: its text, or a photo.
	type Message = ChatMessage & { image?: string };
	let all = $state<Message[]>(
		Array.from({ length: total }, (_, i) => ({
			id: i + 1,
			author: authors[(i * 7 + (i >> 2)) % authors.length]!,
			text: i === 0 ? 'This is where the conversation starts.' : lines[i % lines.length]!,
			// Every 11 minutes, then a quick exchange: the thread shows one time for it (times).
			at: ago(i < total - 6 ? (total - i) * 11 : (total - i) * 2)
		}))
	);
	// A reply, reactions, an edit and a deletion near the end.
	Object.assign(all[total - 6]!, { reactions: [{ key: '🎉', count: 3, mine: true, by: 'You, Ada, Grace' }, { key: '👀', count: 1, by: 'Linus' }] });
	Object.assign(all[total - 4]!, { author: grace, replyTo: total - 6, text: 'Agreed, that was the slow part.', edited: true });
	Object.assign(all[total - 3]!, { author: linus, deleted: true });
	Object.assign(all[total - 2]!, { author: me, text: 'I’ll keep an eye on the error rate.', replyTo: { id: 2, author: grace, text: lines[1] }, status: 'read' });
	// Photos: one alone, which is its own bubble, and one with a caption under it.
	Object.assign(all[total - 10]!, { author: grace, text: '', image: '/sunset.jpg' });
	Object.assign(all[total - 8]!, { author: me, text: 'The view from the offsite. Back on Monday.', image: '/sunset.jpg' });
	Object.assign(all[total - 1]!, { author: ada, text: 'Sounds good. Who is on call tonight?', reactions: [{ key: '👍', count: 2, by: 'Grace, Linus' }] });

	// The loaded window of all: [from, to).
	let from = $state(total - 40);
	let to = $state(total);
	const messages = $derived(all.slice(from, to));
	const page = (ms: number) => new Promise((r) => setTimeout(r, ms));
	let loads = $state(0);

	// ?slow: earlier pages take three seconds, to see the spinner at the top.
	let slow = $state(false);
	async function older() {
		await page(slow ? 3000 : 400);
		from = Math.max(0, from - 30);
		loads++;
	}
	async function newer() {
		await page(400);
		to = Math.min(all.length, to + 30);
	}
	async function around(id: string | number) {
		const i = all.findIndex((m) => m.id === id);
		if (i < 0) return;
		await page(300);
		from = Math.max(0, i - 10);
		to = Math.min(all.length, i + 30);
	}
	function newest() {
		to = all.length;
		from = Math.max(0, to - 40);
	}

	const reads = $state<ChatRead[]>([
		{ author: ada, message: total },
		{ author: grace, message: total - 1 },
		{ author: linus, message: total - 1 }
	]);
	let typing = $state<string[]>([]);
	// What a client sends as its own "is typing": set by the user's input, not by the app filling the draft.
	let threadDraft = $state('');
	let meTyping = $state(false);
	// ?draft=… fills the thread's composer, as an app restoring a room's draft would.
	$effect(() => {
		const d = new URLSearchParams(location.search).get('draft');
		if (d) threadDraft = d;
		// ?moderator lets you remove others' messages too.
		moderator = new URLSearchParams(location.search).has('moderator');
		// ?times=group or every: which messages show their time.
		const t = new URLSearchParams(location.search).get('times');
		if (t === 'group' || t === 'every') times = t;
		// ?look=phone: the phone look on a desktop too; ?look=desktop: never.
		const l = new URLSearchParams(location.search).get('look');
		if (l === 'phone' || l === 'desktop') look = l;
		slow = new URLSearchParams(location.search).has('slow');
	});
	let moderator = $state(false);
	let look = $state<'auto' | 'phone' | 'desktop'>('auto');
	let times = $state<'pause' | 'group' | 'every'>('pause');
	let next = 1000;
	let thread = $state<ReturnType<typeof ChatThread>>();

	function send(text: string, context: { replyTo?: ChatMessage; files: File[] }) {
		const atLatest = to === all.length;
		const files = context.files.map((f) => `📎 ${f.name}`).join('\n');
		const id = next++;
		all.push({ id, author: me, text: [text, files].filter(Boolean).join('\n'), at: Date.now(), status: 'sending', replyTo: context.replyTo?.id });
		if (atLatest) to = all.length;
		setTimeout(() => {
			const m = all.find((x) => x.id === id);
			if (m) m.status = 'sent';
		}, 400);
		setTimeout(() => {
			const m = all.find((x) => x.id === id);
			if (m) m.status = 'delivered';
		}, 1200);
	}
	function receive() {
		const atLatest = to === all.length;
		all.push({ id: next++, author: grace, text: 'A new message from Grace.', at: Date.now() });
		if (atLatest) to = all.length;
		for (const r of reads) if (r.author.id === 'ada') r.message = all[all.length - 1]!.id;
	}
	function react(m: ChatMessage, key: string) {
		const target = all.find((x) => x.id === m.id);
		if (!target) return;
		const list = (target.reactions ??= []);
		const r = list.find((x) => x.key === key);
		if (!r) list.push({ key, count: 1, mine: true, by: 'You' });
		else if (r.mine) {
			r.count--;
			r.mine = false;
			if (r.count === 0) list.splice(list.indexOf(r), 1);
		} else {
			r.count++;
			r.mine = true;
		}
	}
	function edit(m: ChatMessage, text: string) {
		const target = all.find((x) => x.id === m.id);
		if (target) Object.assign(target, { text, edited: true });
	}
	function remove(m: ChatMessage, reason?: string) {
		const target = all.find((x) => x.id === m.id);
		if (target) target.deleted = true;
		toast(reason ? `Message removed: ${reason}` : 'Message deleted');
	}
	function pin(m: ChatMessage) {
		const target = all.find((x) => x.id === m.id);
		if (target) target.pinned = !target.pinned;
		toast(target?.pinned ? 'Message pinned' : 'Message unpinned');
	}

	// The composer on its own.
	let draft = $state('');
	let files = $state<File[]>([]);
	let replying = $state<ComposerQuote | null>(null);
	let editing = $state<ComposerQuote | null>(null);
	let newline = $state(false);
	let sent = $state('Nothing sent yet.');
	function composed(text: string, ctx: { files: File[]; replying: ComposerQuote | null; editing: ComposerQuote | null }) {
		const what = ctx.editing ? 'Saved' : ctx.replying ? `Replied to ${ctx.replying.author}` : 'Sent';
		sent = `${what}: ${text || '(no text)'}${ctx.files.length ? ` with ${ctx.files.map((f) => f.name).join(', ')}` : ''}`;
	}

	// Rows of their own heights.
	type Post = { id: number; title: string; body: string };
	const words = 'Tern lays out every element in Go and measures it on the phone the same way it does in the browser so a list of rows can be as tall as their text needs'.split(' ');
	const post = (id: number): Post => ({ id, title: `Post ${id}`, body: words.slice(0, 4 + ((id * 13) % 28)).join(' ') + '.' });
	let posts = $state<Post[]>(Array.from({ length: 200 }, (_, i) => post(1000 + i)));
	let feed = $state<ReturnType<typeof VirtualList<Post>>>();
	let follow = $state(false);
	let goTo = $state(150);
	let prepended = $state(0);
	function prepend(n = 20) {
		const firstId = posts[0]!.id;
		posts.unshift(...Array.from({ length: n }, (_, i) => post(firstId - n + i)));
		prepended += n;
	}
	function grow() {
		const last = posts[posts.length - 1]!;
		last.body += ' ' + words.join(' ') + '.';
	}
</script>

{#snippet body(m: ChatMessage)}
	{const image = $derived((m as Message).image)}
	{#if image}<img src={image} alt="A sunset over the sea" width="240" height="180" class="photo" />{/if}{#if m.text}<span class="text">{m.text}</span>{/if}
{/snippet}

{#snippet person(p: ChatAuthor)}
	<Avatar name={p.name} size="1.5rem" />
	<span>{p.name}</span>
{/snippet}

<svelte:head><title>Chat · Tern UI</title></svelte:head>

<h1>Chat</h1>
<p class="lead">A thread that loads earlier messages as you scroll up, replies, reactions, read markers and a composer with suggestions and attachments, built on a list whose rows have heights of their own.</p>

<section aria-labelledby="thread">
	<h2 id="thread">Thread</h2>
	<p class="muted">Scroll up to load earlier messages; the one you were reading stays where it was. Hover a message, or Tab to it, for its action bar: quick reactions, the emoji picker, Reply and More. Right-click a message, press Shift+F10 or long-press it on a touch screen for the same actions in a menu. Type @, # or : in the composer.</p>
	<div class="toolbar tern-size-sm">
		<Button variant="secondary" onclick={() => thread?.scrollToMessage(1)}>Jump to the first message</Button>
		<Button variant="secondary" onclick={receive}>Receive a message</Button>
		<Button variant="secondary" aria-pressed={typing.length > 0} onclick={() => (typing = typing.length ? [] : ['Ada', 'Linus'])}>Others typing</Button>
		<Button variant="secondary" onclick={() => thread?.scrollToMessage(messages[0]!.id, { highlight: false })}>Scroll to the top</Button>
		<Button variant="secondary" onclick={() => thread?.scrollToMessage(all[total - 9]!.id, { highlight: false })}>Show the photos</Button>
		<label class="check"><input type="checkbox" bind:checked={slow} /> Slow loading</label>
		<label class="check"><input type="checkbox" checked={look === 'phone'} onchange={(e) => (look = e.currentTarget.checked ? 'phone' : 'auto')} /> Phone look</label>
	</div>
	<ChatThread
		bind:this={thread}
		{messages}
		me="me"
		label="Deploys"
		class="chat"
		{reads}
		{typing}
		{times}
		{look}
		message={body}
		{triggers}
		bind:draft={threadDraft}
		oninput={(text) => (meTyping = text.trim() !== '')}
		onsend={(text, ctx) => ((meTyping = false), send(text, ctx))}
		onreact={react}
		emoji={EmojiPicker}
		onedit={edit}
		ondelete={remove}
		canDelete={(m) => moderator || m.author.id === 'me'}
		onpin={pin}
		onattach={() => {}}
		attachOptions={[
			{ label: 'Location', onselect: () => toast('Share a location') },
			{ label: 'Poll', onselect: () => toast('Start a poll') }
		]}
		onloadolder={older}
		hasOlder={from > 0}
		onloadnewer={newer}
		hasNewer={to < all.length}
		onjump={around}
		onlatest={newest}
	/>
	<p class="muted" data-testid="window">Messages {from + 1} to {to} of {all.length} loaded · {loads} earlier pages{meTyping ? ' · you’re typing' : ''}</p>
</section>

<section aria-labelledby="composer">
	<h2 id="composer">Composer</h2>
	<p class="muted">On its own: suggestions after @, # and :, files from the button, a drop or a paste, and a banner for replying or editing.</p>
	<div class="toolbar tern-size-sm">
		<Button variant="secondary" onclick={() => ((editing = null), (replying = { id: 2, author: 'Grace Hopper', text: lines[1]! }))}>Reply to Grace</Button>
		<Button variant="secondary" onclick={() => ((replying = null), (editing = { id: 7, author: 'You', text: 'Shipping now 🚀' }))}>Edit a message</Button>
		<label class="check"><input type="checkbox" bind:checked={newline} /> Enter adds a line</label>
	</div>
	<div class="composer">
		<Composer bind:value={draft} bind:files bind:replying bind:editing {triggers} onsend={composed} onattach={() => {}} enter={newline ? 'newline' : 'send'} label="Note" placeholder="Write a note: @ for people, # for channels, : for emoji" />
	</div>
	<p class="muted" data-testid="sent" aria-live="polite">{sent}</p>
</section>

<section aria-labelledby="rows">
	<h2 id="rows">Rows of their own heights</h2>
	<p class="muted">A VirtualList measures each row. Adding rows above keeps your place, and a jump to a row not measured yet lands on it.</p>
	<div class="toolbar tern-size-sm">
		<Button variant="secondary" onclick={() => prepend()}>Add 20 above</Button>
		<Button variant="secondary" onclick={grow}>Grow the last row</Button>
		<label class="check">Row <Input class="num" type="number" min="0" max={posts.length - 1} bind:value={goTo} /></label>
		<Button variant="secondary" onclick={() => feed?.scrollToIndex(goTo, 'start')}>Go</Button>
		<label class="check"><input type="checkbox" bind:checked={follow} /> Follow the end</label>
	</div>
	<VirtualList bind:this={feed} items={posts} key={(p) => p.id} estimatedRowHeight={64} height="20rem" label="Posts" {follow} onreachstart={() => prepend()} class="feed">
		{#snippet row(p, i)}
			<article class="post" data-id={p.id}>
				<strong>{p.title}</strong> <span class="muted">· row {i}</span>
				<p>{p.body}</p>
			</article>
		{/snippet}
	</VirtualList>
	<p class="muted" data-testid="posts">{posts.length} rows · {prepended} added above</p>
</section>

<style>
	.lead,
	.muted {
		color: var(--tern-muted);
	}
	section {
		margin-top: 2.5rem;
	}
	section :global(.chat) {
		max-width: 40rem;
		height: 32rem;
	}
	/* On a phone the thread and the composer go from one edge of the screen to the other. */
	@media (max-width: 40rem) {
		section :global(.chat) {
			margin-inline: -1rem;
		}
		.composer {
			margin-inline: -1rem;
			border-inline: 0;
			border-radius: 0;
		}
	}
	.toolbar {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.5rem 0.75rem;
		margin-bottom: 0.75rem;
	}
	.check {
		display: inline-flex;
		align-items: center;
		gap: 0.375rem;
		font-size: 0.875rem;
	}
	.check :global(.num) {
		width: 4.5rem;
	}
	.photo {
		width: 15rem;
		max-width: 100%;
		height: auto;
		aspect-ratio: 4 / 3;
		object-fit: cover;
	}
	.text {
		white-space: pre-wrap;
	}
	.composer {
		max-width: 40rem;
		border: 1px solid var(--tern-border);
		border-radius: var(--tern-radius);
	}
	section :global(.feed) {
		max-width: 40rem;
		background: var(--tern-surface);
		border: 1px solid var(--tern-border);
		border-radius: var(--tern-radius);
	}
	.post {
		padding: 0.625rem 0.875rem;
		border-bottom: 1px solid var(--tern-border);
	}
	.post p {
		margin: 0.25rem 0 0;
		font-size: 0.875rem;
	}
</style>
