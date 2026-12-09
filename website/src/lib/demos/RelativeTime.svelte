<script lang="ts">
	import { RelativeTime } from '@ternkit/tern/ui';

	const now = Date.now();
	const minute = 60_000;
</script>

<ul class="list">
	<li>Deployed <RelativeTime date={now - 40_000} /></li>
	<li>Last build <RelativeTime date={now - 3 * minute} /></li>
	<li>Certificate renews <RelativeTime date={now + 26 * 60 * minute} /></li>
	<li>Created <RelativeTime date={now - 9 * 24 * 60 * minute} /></li>
</ul>

<style>
	.list {
		display: grid;
		gap: 0.5rem;
		margin: 0;
		padding: 0;
		list-style: none;
	}
</style>
