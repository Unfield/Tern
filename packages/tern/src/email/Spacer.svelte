<script lang="ts">
	let {
		height = 24
	}: {
		/** In pixels. */
		height?: number;
	} = $props();
</script>

<table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0">
	<tbody>
		<tr>
			<td {height} style="height:{height}px;font-size:0;line-height:0">&nbsp;</td>
		</tr>
	</tbody>
</table>
