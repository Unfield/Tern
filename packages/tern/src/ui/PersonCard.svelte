<script lang="ts">
	import { getContext, type Snippet } from 'svelte';
	import { tb } from '../runtime/i18n.svelte.js';
	import Avatar from './Avatar.svelte';
	import Skeleton from './Skeleton.svelte';
	import StatusDot from './StatusDot.svelte';
	import { contactRows, hoverCardKey, personSubtitle, presenceKey, presenceTone, type ContactRow, type PersonCardData } from './person.js';

	type Props = {
		/** Who it shows. Only id and name are needed: a field that is missing leaves its row out. */
		person?: PersonCardData | null;
		/** Shows placeholders in its shape while the person loads. */
		loading?: boolean;
		/** Called with the manager when their row is clicked, such as to show their card. Without it the row is plain text. */
		onperson?: (person: PersonCardData) => void;
		/** Buttons under the status, such as "Send message" and "Call". */
		actions?: Snippet<[PersonCardData]>;
		/** Its own border, background and padding. Inside a HoverCard it has none by default, as the card gives it its frame. */
		frame?: boolean;
		class?: string;
	};
	const inCard = getContext<boolean>(hoverCardKey) === true;
	let { person = null, loading = false, onperson, actions, frame = !inCard, class: klass = '' }: Props = $props();

	const subtitle = $derived(person ? personSubtitle(person) : '');
	const rows = $derived(person ? contactRows(person) : []);
	const manager = $derived(person?.manager ?? null);
	const managerLine = $derived(manager ? personSubtitle(manager) : '');
</script>

{#snippet icon(kind: ContactRow['kind'])}
	<svg class="icon" aria-hidden="true" viewBox="0 0 16 16" width="16" height="16" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round">
		{#if kind === 'email'}
			<rect x="2" y="3.5" width="12" height="9" rx="1.5" /><path d="m2.5 4.5 5.5 4 5.5-4" />
		{:else if kind === 'phone'}
			<path d="M5.5 2.5h-2a1 1 0 0 0-1 1.1c.5 5.3 4.6 9.4 9.9 9.9a1 1 0 0 0 1.1-1v-2l-2.6-1-1.4 1.4a8 8 0 0 1-3.4-3.4L7.5 5.1Z" />
		{:else if kind === 'mobile'}
			<rect x="4.5" y="1.5" width="7" height="13" rx="1.5" /><path d="M7 12h2" />
		{:else}
			<path d="M8 14.5s4.5-4.2 4.5-8a4.5 4.5 0 0 0-9 0c0 3.8 4.5 8 4.5 8Z" /><circle cx="8" cy="6.5" r="1.6" />
		{/if}
	</svg>
{/snippet}

{#if loading || !person}
	<div class={['tern-person', klass, { frame }]} role="group" aria-label={tb('tern.ui.person.loading')} aria-busy="true">
		<span class="tern-sr-only" role="status">{tb('tern.ui.person.loading')}</span>
		<div class="head">
			<Skeleton width="3.5rem" height="3.5rem" radius="50%" class="tern-person-skeleton-face" />
			<div class="lines">
				<Skeleton width="70%" height="1rem" />
				<Skeleton width="90%" height="0.75rem" />
				<Skeleton width="45%" height="0.75rem" />
			</div>
		</div>
		<div class="lines rows-skeleton">
			<Skeleton width="100%" height="0.875rem" />
			<Skeleton width="80%" height="0.875rem" />
			<Skeleton width="60%" height="0.875rem" />
		</div>
	</div>
{:else}
	<div class={['tern-person', klass, { frame }]} role="group" aria-label={person.name}>
		<div class="head">
			<span class="face" aria-hidden="true">
				<Avatar name={person.name} src={person.avatar} size="3.5rem" />
				{#if person.presence}
					<span class="presence {person.presence}" data-testid="presence"><span class="dot">{#if person.presence === 'do-not-disturb'}<span class="bar"></span>{/if}</span></span>
				{/if}
			</span>
			<div class="who">
				<p class="name">{person.name}</p>
				{#if subtitle}<p class="title">{subtitle}</p>{/if}
				{#if person.company?.trim()}<p class="company">{person.company}</p>{/if}
				{#if person.presence}<StatusDot tone={presenceTone(person.presence)} label={tb(`tern.ui.person.${presenceKey(person.presence)}`)} class="tern-person-presence" />{/if}
			</div>
		</div>
		{#if person.status?.trim()}<p class="status">{person.status}</p>{/if}
		{#if actions}<div class="actions">{@render actions(person)}</div>{/if}
		{#if rows.length}
			<ul class="contact" aria-label={tb('tern.ui.person.contact')}>
				{#each rows as r (r.kind)}
					<li class="row {r.kind}">
						{@render icon(r.kind)}
						<span class="label">{tb(`tern.ui.person.${r.kind}`)}</span>
						{#if r.href}<a class="value" href={r.href}>{r.value}</a>{:else}<span class="value">{r.value}</span>{/if}
					</li>
				{/each}
			</ul>
		{/if}
		{#if manager}
			<div class="manager">
				<p class="label">{tb('tern.ui.person.manager')}</p>
				{#if onperson}
					<button type="button" class="boss" onclick={() => onperson(manager)}>
						<span aria-hidden="true" class="boss-face"><Avatar name={manager.name} src={manager.avatar} size="2rem" /></span>
						<span class="text"><span class="boss-name">{manager.name}</span>{#if managerLine}<span class="boss-title">{managerLine}</span>{/if}</span>
					</button>
				{:else}
					<div class="boss">
						<span aria-hidden="true" class="boss-face"><Avatar name={manager.name} src={manager.avatar} size="2rem" /></span>
						<span class="text"><span class="boss-name">{manager.name}</span>{#if managerLine}<span class="boss-title">{managerLine}</span>{/if}</span>
					</div>
				{/if}
			</div>
		{/if}
	</div>
{/if}

<style>
	.tern-person {
		box-sizing: border-box;
		display: flex;
		flex-direction: column;
		gap: 0.75rem;
		width: 100%;
		min-width: 16rem;
		max-width: 22rem;
		color: var(--tern-fg);
		font-size: 0.875rem;
		line-height: 1.4;
		text-align: start;
	}
	.frame {
		width: 22rem;
		max-width: 100%;
		min-width: 0;
		padding: 1rem;
		background: var(--tern-surface);
		border: 1px solid var(--tern-border);
		border-radius: var(--tern-radius);
		box-shadow: var(--tern-shadow);
	}
	p {
		margin: 0;
	}
	.head {
		display: flex;
		align-items: center;
		gap: 0.875rem;
	}
	.face {
		position: relative;
		flex: none;
		width: 3.5rem;
		height: 3.5rem;
	}
	/* The presence on the avatar: a ring of the card's color around the dot. */
	.presence {
		position: absolute;
		right: -2px;
		bottom: -2px;
		display: flex;
		align-items: center;
		justify-content: center;
		width: 1.125rem;
		height: 1.125rem;
		border-radius: 50%;
		background: var(--tern-surface);
	}
	.dot {
		display: flex;
		align-items: center;
		justify-content: center;
		width: 0.75rem;
		height: 0.75rem;
		border-radius: 50%;
		background: var(--tern-success);
	}
	.busy .dot,
	.do-not-disturb .dot {
		background: var(--tern-danger);
	}
	.away .dot {
		background: var(--tern-warning);
	}
	/* Offline is a ring, so it differs by more than color. */
	.offline .dot {
		width: 0.625rem;
		height: 0.625rem;
		background: transparent;
		border: 2px solid var(--tern-muted);
	}
	.bar {
		width: 0.4375rem;
		height: 2px;
		border-radius: 1px;
		background: var(--tern-surface);
	}
	.who {
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		gap: 0.125rem;
		min-width: 0;
	}
	.name {
		font-size: 1rem;
		font-weight: 650;
		line-height: 1.3;
	}
	.title,
	.company {
		color: var(--tern-muted);
	}
	.who :global(.tern-person-presence) {
		margin-top: 0.125rem;
		font-size: 0.8125rem;
	}
	.status {
		padding: 0.5rem 0.625rem;
		font-size: 0.8125rem;
		color: var(--tern-fg);
		background: var(--tern-surface-2);
		border-radius: var(--tern-radius-sm);
	}
	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: 0.5rem;
	}
	.contact {
		display: flex;
		flex-direction: column;
		gap: 0.5rem;
		margin: 0;
		padding: 0.75rem 0 0;
		list-style: none;
		border-top: 1px solid var(--tern-border);
	}
	/* Icon, label and value on one line. */
	.row {
		display: flex;
		align-items: center;
		gap: 0.625rem;
		min-width: 0;
	}
	.icon {
		flex: none;
		color: var(--tern-muted);
	}
	.row .label {
		flex: none;
		width: 3.75rem;
	}
	.text {
		display: flex;
		flex-direction: column;
		min-width: 0;
	}
	.label {
		font-size: 0.75rem;
		color: var(--tern-muted);
	}
	.value {
		min-width: 0;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	a.value {
		color: var(--tern-accent);
		text-decoration: none;
	}
	a.value:hover {
		text-decoration: underline;
	}
	a.value:focus-visible {
		outline: 2px solid var(--tern-ring);
		outline-offset: 2px;
		border-radius: 2px;
	}
	.manager {
		display: flex;
		flex-direction: column;
		gap: 0.375rem;
		padding-top: 0.75rem;
		border-top: 1px solid var(--tern-border);
	}
	.boss {
		display: flex;
		align-items: center;
		gap: 0.625rem;
		min-width: 0;
		margin: 0 -0.375rem;
		padding: 0.375rem;
		font: inherit;
		color: inherit;
		text-align: start;
		background: none;
		border: 0;
		border-radius: var(--tern-radius-sm);
	}
	button.boss {
		cursor: pointer;
	}
	button.boss:hover {
		background: var(--tern-surface-2);
	}
	button.boss:active {
		background: var(--tern-surface-2);
	}
	button.boss:focus-visible {
		outline: 2px solid var(--tern-ring);
		outline-offset: 0;
	}
	.boss-face {
		display: flex;
		flex: none;
	}
	.boss-name {
		font-weight: 600;
	}
	.boss-title {
		font-size: 0.8125rem;
		color: var(--tern-muted);
	}
	.lines {
		display: flex;
		flex-direction: column;
		gap: 0.5rem;
		min-width: 0;
	}
	.head .lines {
		flex: 1;
	}
	.rows-skeleton {
		padding-top: 0.75rem;
		border-top: 1px solid var(--tern-border);
	}
</style>
