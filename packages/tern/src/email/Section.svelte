<script lang="ts">
	import type { Snippet } from 'svelte';
	import { css, hook, light, px, setTheme, sides, theme } from './theme.js';

	let {
		background,
		padding = 24,
		radius = 8,
		align,
		children
	}: {
		/** White by default; "transparent" shows the email's background. */
		background?: string;
		/** Pixels, or a CSS padding such as "16px 24px". */
		padding?: number | string;
		/** The corner radius, in pixels. Outlook on Windows draws square corners. */
		radius?: number;
		align?: 'left' | 'center' | 'right';
		children: Snippet;
	} = $props();

	const parent = theme();
	const transparent = $derived(background === 'transparent');
	// A background of your own keeps its colors in dark mode, and so does
	// what's on it.
	const own = $derived(background !== undefined && !transparent);
	const bg = $derived(background ?? light.surface);

	setTheme({
		get width() {
			return parent.width - sides(padding);
		},
		color: parent.color,
		accent: parent.accent,
		get dark() {
			return parent.dark && !own;
		}
	});
</script>

<table
	role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0"
	bgcolor={transparent ? undefined : bg}
	class={hook(parent, 'tern-surface', !transparent && !own)}
	style={css(!transparent && `background-color:${bg}`, !transparent && radius > 0 && `border-radius:${radius}px;border-collapse:separate`)}
>
	<tbody>
		<tr>
			<td {align} style={css(`padding:${px(padding)}`)}>{@render children()}</td>
		</tr>
	</tbody>
</table>
