<script lang="ts">
	import type { Snippet } from 'svelte';
	import { setRow, theme } from './theme.js';

	let {
		columns = 2,
		gap = 16,
		children
	}: {
		/** How many columns the row is divided into; a Column can span several. */
		columns?: number;
		/** The space between columns, in pixels. */
		gap?: number;
		children: Snippet;
	} = $props();

	const t = theme();
	let next = 0;
	setRow({
		get columns() {
			return columns;
		},
		get gap() {
			return gap;
		},
		width: t.width,
		take(span) {
			const i = next;
			next += span;
			return i;
		}
	});
</script>

<!--
	Columns are inline blocks with a maximum width, so they sit side by side
	when there's room and stack when there isn't. Outlook on Windows doesn't
	know max-width: it gets a table cell for each.
-->
<table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0">
	<tbody>
		<tr>
			<td style="font-size:0;text-align:left">
				{@html `<!--[if mso]><table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0"><tr><![endif]-->`}
				{@render children()}
				{@html '<!--[if mso]></tr></table><![endif]-->'}
			</td>
		</tr>
	</tbody>
</table>
