<script lang="ts">
	import { hook, light, theme } from './theme.js';

	let {
		color,
		spacing = 24
	}: {
		color?: string;
		/** The space above and below, in pixels. */
		spacing?: number;
	} = $props();

	const t = theme();
</script>

<table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0">
	<tbody>
		<tr>
			<td style="padding:{spacing}px 0">
				<table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0">
					<tbody>
						<tr>
							<td class={hook(t, 'tern-border', color === undefined)} style="border-top:1px solid {color ?? light.border};font-size:0;line-height:0">&nbsp;</td>
						</tr>
					</tbody>
				</table>
			</td>
		</tr>
	</tbody>
</table>
