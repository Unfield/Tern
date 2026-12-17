<script lang="ts">
	import { NotificationInbox, type InboxNotification } from '@ternkit/tern/ui';

	const now = Date.now();
	let notifications = $state<InboxNotification[]>([
		{ id: 1, title: 'Deploy succeeded', body: 'api is live in fra and hel.', at: now - 4 * 60e3, tone: 'success' },
		{ id: 2, title: 'Ada mentioned you', body: '“Can you look at the flaky test?”', at: now - 40 * 60e3, tone: 'accent' },
		{ id: 3, title: 'Usage at 82%', body: 'Bandwidth for this month.', at: now - 26 * 3600e3, tone: 'warning', read: true }
	]);
</script>

<NotificationInbox bind:notifications />
