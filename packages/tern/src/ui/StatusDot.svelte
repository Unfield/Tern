<script lang="ts">
	type Props = {
		/** success for ready or healthy, warning, danger for failed, accent for in progress, neutral for queued or stopped. */
		tone?: 'success' | 'warning' | 'danger' | 'accent' | 'neutral';
		/** The state in words. It is always read; hideLabel only hides it visually. */
		label: string;
		hideLabel?: boolean;
		/** Pulses, for something in progress. */
		pulse?: boolean;
		class?: string;
	};
	let { tone = 'neutral', label, hideLabel = false, pulse = false, class: klass = '' }: Props = $props();
</script>

<span class="tern-status {tone} {klass}" title={hideLabel ? label : undefined}>
	<span class={['dot', { pulse }]} aria-hidden="true"></span>
	<span class={{ 'tern-sr-only': hideLabel }}>{label}</span>
</span>

<style>
	.tern-status {
		display: inline-flex;
		align-items: center;
		gap: 0.45rem;
		font-size: 0.8125rem;
		font-weight: 550;
		white-space: nowrap;
		--c: var(--tern-muted);
	}
	.success {
		--c: var(--tern-success);
	}
	.warning {
		--c: var(--tern-warning);
	}
	.danger {
		--c: var(--tern-danger);
	}
	.accent {
		--c: var(--tern-accent);
	}
	.dot {
		position: relative;
		flex: none;
		width: 0.5rem;
		height: 0.5rem;
		border-radius: 50%;
		background: var(--c);
		box-shadow: 0 0 0 3px color-mix(in oklch, var(--c) 22%, transparent);
	}
	/* Queued or stopped: a ring, so it differs from the others by more than color. */
	.neutral .dot {
		background: transparent;
		box-shadow: inset 0 0 0 1.5px var(--c);
	}
	.pulse::after {
		content: '';
		position: absolute;
		inset: 0;
		border-radius: 50%;
		background: var(--c);
		animation: pulse 1.6s ease-out infinite;
	}
	@keyframes pulse {
		from {
			opacity: 0.6;
			scale: 1;
		}
		to {
			opacity: 0;
			scale: 2.6;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.pulse::after {
			animation: none;
		}
	}
</style>
