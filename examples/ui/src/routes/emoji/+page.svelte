<script lang="ts">
	import { i18n, setLocale } from '@ternkit/tern';
	import { Button, ChatThread, Composer, ContextMenu, EmojiPicker, quickReactions, type ChatAuthor, type ChatMessage, type MenuItem } from '@ternkit/tern/ui';

	let picked = $state('');
	let sheetPicked = $state('');
	let embeddedPicked = $state('');
	let draft = $state('');
	let sent = $state<string[]>([]);

	// A short thread whose reactions use the picker.
	const me: ChatAuthor = { id: 'me', name: 'You' };
	const ada: ChatAuthor = { id: 'ada', name: 'Ada Lovelace' };
	const at = Date.parse('2026-11-10T09:00:00Z');
	let messages = $state<ChatMessage[]>([
		{ id: 1, author: ada, text: 'The release is out.', at, reactions: [{ key: '🎉', count: 2, by: 'Grace, Linus' }] },
		{ id: 2, author: me, text: 'Great work, everyone!', at: at + 60_000, reactions: [{ key: '❤️', count: 1, by: 'Ada' }] }
	]);
	function react(m: ChatMessage, key: string) {
		const target = messages.find((x) => x.id === m.id);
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

	// A context menu with a row of quick reactions and the whole picker.
	let reaction = $state('');
	let area = $state<HTMLElement>();
	let menuPicker = $state(false);
	const items: MenuItem[] = [
		{
			label: 'Reactions',
			row: [
				...quickReactions.map((k) => ({ label: k, ariaLabel: `React with ${k}`, onselect: () => (reaction = k) })),
				// After the menu has closed and given focus back.
				{ label: 'More reactions…', icon: smile, onselect: () => setTimeout(() => (menuPicker = true)) }
			]
		},
		{ separator: true },
		{ label: 'Copy text', onselect: () => (reaction = 'copied') }
	];

	const german = $derived(i18n.locale === 'de');
</script>

{#snippet smile()}
	<svg aria-hidden="true" viewBox="0 0 16 16" width="16" height="16" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round"><circle cx="7" cy="8.5" r="5" /><path d="M5.2 9.8c.9 1 2.7 1 3.6 0M5.5 7h0M8.5 7h0M13 1.5v4M11 3.5h4" /></svg>
{/snippet}

<svelte:head><title>Emoji picker · Tern UI</title></svelte:head>

<h1>Emoji picker</h1>
<p class="lead">
	System emoji with names and search in English and German, recently used ones and skin tones. The data (from emojibase, MIT) loads when a picker first opens. English words also match on German pages.
</p>
<div class="row">
	<span id="lang">Language</span>
	<div class="row" role="group" aria-labelledby="lang">
		<Button size="sm" variant={german ? 'secondary' : 'primary'} aria-pressed={!german} onclick={() => setLocale('en')}>English</Button>
		<Button size="sm" variant={german ? 'primary' : 'secondary'} aria-pressed={german} onclick={() => setLocale('de')}>Deutsch</Button>
	</div>
</div>

<section aria-labelledby="popover">
	<h2 id="popover">Popover</h2>
	<p>Opens next to its button on wide screens, and as a bottom sheet on phones. Skin tones are on.</p>
	<div class="row">
		<EmojiPicker skinTones onpick={(e) => (picked = e)}>
			{#snippet trigger(props)}<Button variant="secondary" {...props}>Pick an emoji</Button>{/snippet}
		</EmojiPicker>
		<span data-testid="picked">Picked: {picked || 'nothing yet'}</span>
	</div>
</section>

<section aria-labelledby="sheet">
	<h2 id="sheet">Sheet</h2>
	<p>Always a bottom sheet, as on a phone.</p>
	<div class="row">
		<EmojiPicker sheet onpick={(e) => (sheetPicked = e)}>
			{#snippet trigger(props)}<Button variant="secondary" {...props}>Open the emoji sheet</Button>{/snippet}
		</EmojiPicker>
		<span data-testid="sheet-picked">Picked: {sheetPicked || 'nothing yet'}</span>
	</div>
</section>

<section aria-labelledby="composer">
	<h2 id="composer">In a composer</h2>
	<p>The emoji button inserts at the caret.</p>
	<div class="frame">
		<Composer
			bind:value={draft}
			emoji={{ picker: EmojiPicker, skinTones: true }}
			label="Emoji message"
			onsend={(text) => {
				sent = [...sent, text];
			}}
		/>
	</div>
	{#if sent.length}<p data-testid="sent">Sent: {sent.at(-1)}</p>{/if}
</section>

<section aria-labelledby="reactions">
	<h2 id="reactions">Chat reactions</h2>
	<p>A message's action bar has the quick reactions and a button for the picker, and so does its context menu; the add-reaction button under the reactions opens the picker too.</p>
	<div class="frame thread">
		<ChatThread {messages} me="me" label="Release" onreact={react} emoji={EmojiPicker} />
	</div>
</section>

<section aria-labelledby="context">
	<h2 id="context">In a context menu</h2>
	<ContextMenu label="Message actions" {items}>
		<button bind:this={area} type="button" class="context" data-testid="emoji-context">Right-click, long-press or press Shift+F10 here to react</button>
	</ContextMenu>
	{#if area}
		<EmojiPicker bind:open={menuPicker} anchor={area} label="React to the message" onpick={(e) => (reaction = e)} />
	{/if}
	<p data-testid="reaction">Reaction: {reaction || 'none yet'}</p>
</section>

<section aria-labelledby="embedded">
	<h2 id="embedded">Embedded</h2>
	<p>Part of the page; its data loads when it scrolls into view. Recently used emoji are kept in localStorage.</p>
	<EmojiPicker label="Status emoji" skinTones onpick={(e) => (embeddedPicked = e)} />
	<p data-testid="embedded-picked">Picked: {embeddedPicked || 'nothing yet'}</p>
</section>

<style>
	.lead {
		color: var(--tern-muted);
	}
	section {
		margin-top: 2.5rem;
	}
	.row {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.75rem;
	}
	.frame {
		border: 1px solid var(--tern-border);
		border-radius: var(--tern-radius);
		overflow: hidden;
	}
	.thread :global(.tern-chat) {
		height: 22rem;
	}
	.context {
		display: grid;
		place-items: center;
		width: 100%;
		height: 7rem;
		font: inherit;
		color: var(--tern-muted);
		background: var(--tern-surface);
		border: 1px dashed var(--tern-border-strong);
		border-radius: var(--tern-radius);
	}
	.context:focus-visible {
		outline: 2px solid var(--tern-ring);
		outline-offset: 2px;
	}
</style>
