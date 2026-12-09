<script lang="ts">
	import { Avatar, HoverCard } from '@ternkit/tern/ui';
</script>

<p>
	Deployed by
	<HoverCard>
		{#snippet trigger(props)}<a href="#ada" {...props}>Ada Lovelace</a>{/snippet}
		<div class="profile">
			<Avatar name="Ada Lovelace" />
			<div>
				<strong>Ada Lovelace</strong>
				<p>Owner · 214 deployments this month</p>
			</div>
		</div>
	</HoverCard>
	12 minutes ago.
</p>

<style>
	a {
		color: var(--tern-accent);
	}
	.profile {
		display: flex;
		gap: 0.75rem;
	}
	.profile p {
		margin: 0.15rem 0 0;
		color: var(--tern-muted);
	}
</style>
