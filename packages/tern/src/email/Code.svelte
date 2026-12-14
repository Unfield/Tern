<script lang="ts">
	import { cell, hook, light, mono, theme } from './theme.js';

	let {
		code,
		background
	}: {
		/** The code; its spaces and line breaks are kept. */
		code: string;
		background?: string;
	} = $props();

	const t = theme();
	const bg = $derived(background ?? light.code);
</script>

<table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0" style="margin:0 0 16px">
	<tbody>
		<tr>
			<td {...cell({ bgcolor: bg, class: hook(t, 'tern-code', background === undefined), style: `background-color:${bg};color:${t.color};border-radius:6px;padding:12px 16px` })}
				><pre
					style="margin:0;font-family:{mono};font-size:13px;line-height:20px;white-space:pre-wrap;word-break:break-word;mso-line-height-rule:exactly">{code}</pre></td
			>
		</tr>
	</tbody>
</table>
