<script lang="ts">
	import { onMount } from 'svelte';
	import { saveToPhotos } from '@ternkit/tern/device';
	import { ChatThread, toast, type ChatMessage } from '@ternkit/tern/ui';

	// A chat with a big photo, as an app shows the photos it loads: a
	// landscape JPEG of about 2 MB (/landscape.jpg, 4032 × 3024), fetched,
	// made a Blob and shown from its object URL, and the same photo from
	// its URL. Each is a figure with the picture's aspect ratio and a rem
	// width, the img covering it. The time's pill lies over the picture,
	// with a light hairline: over the dark rocks its scrim alone has no
	// edge. The photo from the object URL arrives after its bubble and
	// still becomes a media message.
	// The buttons save the photo to Photos from a Blob, a File, an object
	// URL, a data: URL and its URL, and read the object URL with fetch.
	const me = { id: 'me', name: 'You' };
	const ben = { id: 'ben', name: 'Ben Krause' };
	const at = (min: number) => Date.now() - min * 60_000;
	type Message = ChatMessage & { image?: string; ratio?: string };
	let blob = $state<Blob | null>(null);
	let objectURL = $state('');
	let status = $state('Loading the photo');
	let read = $state('');
	// Reactions by message, which a long press on a bubble changes.
	let reactions = $state<Record<number, NonNullable<ChatMessage['reactions']>>>({ 5: [{ key: '❤️', count: 1, mine: true, by: 'You' }] });
	const base = $derived<Message[]>([
		{ id: 1, author: ben, text: 'tall.png', image: '/tall.png', ratio: '1 / 3', media: true, at: at(30) },
		{ id: 2, author: me, text: 'notes.png', image: '/light.png', ratio: '4 / 3', media: true, at: at(28) },
		{ id: 3, author: ben, text: 'The photos from the waterfall, straight from the camera.', at: at(26) },
		{ id: 4, author: ben, text: 'waterfall-2.jpg', image: '/landscape.jpg?v=2', ratio: '4032 / 3024', media: true, at: at(20) },
		{ id: 5, author: me, text: 'waterfall.jpg', image: objectURL, ratio: '4032 / 3024', at: at(18) }
	]);

	const messages = $derived(base.map((m) => ({ ...m, reactions: reactions[m.id as number] })));

	function react(m: ChatMessage, key: string) {
		const id = m.id as number;
		reactions[id] ??= [];
		const list = reactions[id];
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

	onMount(() => {
		void (async () => {
			try {
				const r = await fetch('/landscape.jpg');
				const b = await r.blob();
				blob = b;
				objectURL = URL.createObjectURL(b);
				status = `Photo loaded: ${b.size} bytes`;
			} catch (e) {
				status = `Photo failed: ${(e as Error).message}`;
			}
		})();
	});

	// The object URL read back with fetch, as an app does to upload or share it.
	async function fetchBack() {
		try {
			const r = await fetch(objectURL);
			const bytes = new Uint8Array(await r.arrayBuffer());
			read = `Fetched ${bytes.length} bytes, ${bytes[0] === 0xff && bytes[1] === 0xd8 ? 'a JPEG' : 'no JPEG'}`;
		} catch (e) {
			read = `Fetch failed: ${(e as Error).message}`;
		}
	}

	async function dataURL(b: Blob): Promise<string> {
		return new Promise((resolve, reject) => {
			const r = new FileReader();
			r.onload = () => resolve(String(r.result));
			r.onerror = () => reject(r.error);
			r.readAsDataURL(b);
		});
	}

	const an = (from: string) => (from.startsWith('object') ? 'an' : 'a');

	async function save(from: 'Blob' | 'File' | 'object URL' | 'data URL' | 'URL') {
		if (!blob) return;
		try {
			if (from === 'Blob') await saveToPhotos(blob);
			else if (from === 'File') await saveToPhotos(new File([blob], 'waterfall.jpg', { type: 'image/jpeg' }));
			else if (from === 'object URL') await saveToPhotos(objectURL, { name: 'waterfall.jpg' });
			else if (from === 'data URL') await saveToPhotos(await dataURL(blob));
			else await saveToPhotos('/landscape.jpg');
			toast(`Saved from ${an(from)} ${from}`);
		} catch (e) {
			toast(`Not saved from ${an(from)} ${from}: ${(e as Error).message}`);
		}
	}
</script>

<svelte:head><title>Chat with a big photo</title></svelte:head>

{#snippet message(m: ChatMessage)}
	{const x = $derived(m as Message)}
	{#if x.image !== undefined}
		{#if x.image}
			<figure class="image app" style="aspect-ratio: {x.ratio}; width: 17rem"><img src={x.image} alt={x.text} style="aspect-ratio: {x.ratio}" /></figure>
		{:else}
			<figure class="image app" style="aspect-ratio: {x.ratio}; width: 17rem"></figure>
		{/if}
	{:else}
		<span class="text">{m.text}</span>
	{/if}
{/snippet}

<div class="room" data-native-tabs="hidden">
	<div class="tools">
		<p>{status}{read ? ` · ${read}` : ''}</p>
		<div class="buttons">
			<button type="button" disabled={!blob} onclick={fetchBack}>Fetch the object URL</button>
			{#each ['Blob', 'File', 'object URL', 'data URL', 'URL'] as const as from (from)}
				<button type="button" disabled={!blob} onclick={() => save(from)}>Save from {an(from)} {from}</button>
			{/each}
		</div>
	</div>
	<ChatThread {messages} {message} me="me" label="Big photo" look="phone" flush onreact={react} onreply={() => {}} onsave={(m) => save(m.id === 4 ? 'URL' : 'Blob')} />
</div>

<style>
	.room {
		display: flex;
		flex-direction: column;
		height: 100dvh;
	}
	@media (display-mode: native) {
		.room {
			margin: -1.25rem -1rem -2.5rem;
		}
	}
	.tools {
		padding: 0.5rem 1rem;
		font-size: 0.8125rem;
	}
	.tools p {
		margin: 0 0 0.375rem;
	}
	.buttons {
		display: flex;
		flex-wrap: wrap;
		gap: 0.375rem;
	}
	.buttons button {
		font: inherit;
		padding: 0.25rem 0.5rem;
		border: 1px solid var(--tern-border);
		border-radius: 0.375rem;
		background: var(--tern-surface);
		color: var(--tern-text);
	}
	.room :global(.tern-chat) {
		flex: 1;
		min-height: 0;
		height: auto;
	}
	/* An app's media snippet, as it is: a flex figure with a max-height,
	   its img as wide as it, at its height. */
	.image {
		margin: 0;
		max-width: 100%;
		max-height: 20rem;
		border-radius: var(--tern-radius, 0.5rem);
		overflow: hidden;
		background: var(--tern-surface-2, var(--tern-border));
		display: flex;
		align-items: center;
		justify-content: center;
	}
	.image img {
		display: block;
		width: 100%;
		height: auto;
		max-height: 20rem;
		object-fit: cover;
	}
	.text {
		white-space: pre-wrap;
	}
</style>
