<script lang="ts">
	import { Diff } from '@ternkit/tern/ui';

	const before = `{
  "name": "web",
  "build": "output",
  "regions": ["fra"]
}`;
	const after = `{
  "name": "web",
  "build": "output",
  "goarch": "arm64",
  "regions": ["fra", "hel"]
}`;
</script>

<Diff {before} {after} language="json" title="tern.json" />
