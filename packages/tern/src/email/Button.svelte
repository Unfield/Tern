<script lang="ts">
	import type { Snippet } from 'svelte';
	import { cell, css, hook, light, theme } from './theme.js';

	let {
		href,
		background,
		color,
		align = 'left',
		radius = 8,
		children
	}: {
		href: string;
		/** The email's accent color by default. */
		background?: string;
		/** The color of the label: white by default. */
		color?: string;
		align?: 'left' | 'center' | 'right';
		/** The corner radius, in pixels. Outlook on Windows draws square corners. */
		radius?: number;
		children: Snippet;
	} = $props();

	const t = theme();
	const bg = $derived(background ?? t.accent);
	const themed = $derived(background === undefined && color === undefined);
	const round = $derived(radius > 0 && `border-radius:${radius}px`);
</script>

<!--
	The link's padding makes the whole button clickable. Outlook on Windows
	ignores padding on links: mso-padding-alt pads the cell instead, and
	there only the label is clickable.
-->
<table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0">
	<tbody>
		<tr>
			<td {align} style="padding:0 0 16px">
				<table role="presentation" cellpadding="0" cellspacing="0" border="0">
					<tbody>
						<tr>
							<td {...cell({ bgcolor: bg, class: hook(t, 'tern-button', themed), style: css(`background-color:${bg}`, round, 'mso-padding-alt:12px 24px') })}>
								<a
									{href}
									class={hook(t, 'tern-button', themed)}
									style={css(
										'display:inline-block',
										'padding:12px 24px',
										round,
										`background-color:${bg}`,
										`color:${color ?? light.accentText}`,
										'font-size:16px',
										'font-weight:600',
										'line-height:20px',
										'text-decoration:none',
										'mso-line-height-rule:exactly'
									)}>{@render children()}</a
								>
							</td>
						</tr>
					</tbody>
				</table>
			</td>
		</tr>
	</tbody>
</table>
