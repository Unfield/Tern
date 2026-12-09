<script lang="ts">
	import { CodeBlock } from '@ternkit/tern/ui';

	const code = `package items

import "github.com/Unfield/Tern/kit"

var Access = kit.Public

// Load lists the newest items.
func Load(c *kit.Ctx) (Data, error) {
	items, err := store.List(c, 20)
	return Data{Items: items}, err
}`;
</script>

<CodeBlock {code} language="go" title="src/routes/items/page.server.go" lineNumbers marked="9-10" />
