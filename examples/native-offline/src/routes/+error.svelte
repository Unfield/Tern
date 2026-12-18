<script lang="ts">
	import { page } from '@ternkit/tern';
</script>

<h1>{page.status}</h1>
<p>{page.error?.message}</p>
<p><a href="/">Back to the notes</a></p>
