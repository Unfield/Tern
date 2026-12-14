<script lang="ts">
	import type { Snippet } from 'svelte';
	import { css, row, setTheme, theme } from './theme.js';

	let {
		span = 1,
		align,
		valign = 'top',
		children
	}: {
		/** How many of the row's columns this one takes. */
		span?: number;
		align?: 'left' | 'center' | 'right';
		valign?: 'top' | 'middle' | 'bottom';
		children: Snippet;
	} = $props();

	const r = row();
	const parent = theme();
	const { width, left, right } = place();

	setTheme({ width: width - left - right, color: parent.color, accent: parent.accent, dark: parent.dark });

	// Takes the column's place in the row once, as it renders.
	function place() {
		const first = r.take(span);
		// The gap is split between neighbors; the outer edges get none.
		return {
			width: Math.floor((r.width * span) / r.columns),
			left: first === 0 ? 0 : r.gap / 2,
			right: first + span >= r.columns ? 0 : r.gap / 2
		};
	}
</script>

{@html `<!--[if mso]><td width="${width}" valign="${valign}"><![endif]-->`}
<div class="tern-col" style={css('display:inline-block', 'width:100%', `max-width:${width}px`, `vertical-align:${valign}`, 'font-size:16px', 'line-height:24px', `text-align:${align ?? 'left'}`)}>
	<table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0">
		<tbody>
			<tr>
				<td class="tern-col-pad" style="padding:0 {right}px 0 {left}px">{@render children()}</td>
			</tr>
		</tbody>
	</table>
</div>
{@html '<!--[if mso]></td><![endif]-->'}
