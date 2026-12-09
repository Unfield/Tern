<script lang="ts">
	import { AspectRatio } from '@ternkit/tern/ui';
</script>

<div class="frame">
	<AspectRatio ratio={16 / 9}>
		<div class="preview" role="img" aria-label="Preview of the latest deployment"></div>
	</AspectRatio>
</div>

<style>
	.frame {
		width: 100%;
		max-width: 24rem;
	}
	.preview {
		position: absolute;
		inset: 0;
		border-radius: var(--tern-radius);
		background: linear-gradient(135deg, var(--tern-accent), var(--tern-accent-soft));
	}
</style>
