<script lang="ts">
	import { saveToPhotos } from '@ternkit/tern/device';
	import { ChatThread, EmojiPicker, toast, type ChatMessage } from '@ternkit/tern/ui';

	// A chat with photos on the whole screen, as a phone's chat app shows
	// it. A long press on a bubble lifts it with the platform's own menu in
	// Tern Native: the quick reactions on top (mine selected), then Reply,
	// Copy, Edit, Delete; a photo's menu has Save and Share instead of Copy
	// and Edit. The landscape photo is a figure with an aspect ratio, a rem
	// width and a covering img; the light one keeps its corners by a hairline.
	const me = { id: 'me', name: 'You' };
	const ben = { id: 'ben', name: 'Ben Krause' };
	const at = (min: number) => Date.now() - min * 60_000;
	type Message = ChatMessage & { image?: string; shape?: string };
	let messages = $state<Message[]>([
		{ id: 1, author: ben, text: 'Morning! Here are the photos from the trip.', at: at(50), reactions: [{ key: '👍', count: 1, mine: true, by: 'You' }] },
		{ id: 2, author: ben, text: 'sunset.jpg', image: '/sunset.jpg', shape: 'wide', media: true, at: at(48), reactions: [{ key: '❤️', count: 1, by: 'Ben' }] },
		{ id: 3, author: me, text: 'notes.png', image: '/light.png', shape: 'doc', media: true, at: at(40) },
		{ id: 4, author: me, text: 'sunset-2.jpg', image: '/sunset.jpg', shape: 'wide', media: true, at: at(30), reactions: [{ key: '😮', count: 2, mine: true, by: 'You, Ben' }] },
		{ id: 7, author: ben, text: 'panorama.jpg', image: '/sunset.jpg', shape: 'wide big', media: true, at: at(20), reactions: [{ key: '🔥', count: 1, by: 'Ben' }] },
		{ id: 5, author: ben, text: 'Great shots. Shall we meet on Thursday at ten?', at: at(12) },
		{ id: 6, author: me, text: 'Yes, ten works. I will bring the numbers.', at: at(10), status: 'read' }
	]);
	let next = 100;

	function react(m: ChatMessage, key: string) {
		const t = messages.find((x) => x.id === m.id);
		if (!t) return;
		const list = (t.reactions ??= []);
		const r = list.find((x) => x.key === key);
		if (!r) list.push({ key, count: 1, mine: true, by: 'You' });
		else if (r.mine) {
			r.count--;
			r.mine = false;
			if (!r.count) list.splice(list.indexOf(r), 1);
		} else {
			r.count++;
			r.mine = true;
		}
	}
	const imageOf = (m: ChatMessage) => (m as Message).image ?? '';
	async function save(m: ChatMessage) {
		try {
			await saveToPhotos(imageOf(m), { name: m.text });
			toast('Saved to Photos');
		} catch (e) {
			toast(`Not saved: ${(e as Error).message}`);
		}
	}
	async function share(m: ChatMessage) {
		try {
			const r = await fetch(imageOf(m));
			const b = await r.blob();
			await navigator.share({ files: [new File([b], m.text, { type: b.type || 'image/jpeg' })] });
		} catch (e) {
			if ((e as Error).name !== 'AbortError') toast(`Not shared: ${(e as Error).message}`);
		}
	}
</script>

<svelte:head><title>Chat with photos</title></svelte:head>

{#snippet message(m: ChatMessage)}
	{const x = $derived(m as Message)}
	{#if x.image}
		<figure class="photo {x.shape}"><img src={x.image} alt={x.text} /></figure>
	{:else}
		<span class="text">{m.text}</span>
	{/if}
{/snippet}

<div class="room" data-native-tabs="hidden">
	<ChatThread
		{messages}
		{message}
		me="me"
		label="Photos"
		look="phone"
		flush
		onsend={(text) => messages.push({ id: next++, author: me, text, at: Date.now() })}
		onreact={react}
		emoji={EmojiPicker}
		onreply={() => {}}
		onedit={(m, text) => {
			const t = messages.find((x) => x.id === m.id);
			if (t) Object.assign(t, { text, edited: true });
		}}
		ondelete={(m) => {
			const t = messages.find((x) => x.id === m.id);
			if (t) t.deleted = true;
		}}
		onsave={save}
		onshare={share}
	/>
</div>

<style>
	.room {
		display: flex;
		flex-direction: column;
		height: 100dvh;
	}
	/* In the app the room is the page, the gallery's margins undone. */
	@media (display-mode: native) {
		.room {
			margin: -1.25rem -1rem -2.5rem;
		}
	}
	.room :global(.tern-chat) {
		flex: 1;
		min-height: 0;
		height: auto;
	}
	/* A figure with an aspect ratio and a width in rem, the img covering it. */
	.photo {
		margin: 0;
		aspect-ratio: 4 / 3;
		width: calc(15 * 1rem + 0.5rem);
		max-width: 100%;
	}
	/* Wider than the bubble may be: max-width holds it. */
	.photo.big {
		position: relative;
		width: calc(26 * 1rem);
		overflow: hidden;
		border-radius: inherit;
		background: #ddd;
	}
	/* The img laid over the figure, as an aspect-ratio box often has it. */
	.photo.big img {
		position: absolute;
		inset: 0;
	}
	.photo.doc {
		width: 12rem;
	}
	.photo img {
		display: block;
		width: 100%;
		height: 100%;
		object-fit: cover;
	}
	.text {
		white-space: pre-wrap;
	}
</style>
