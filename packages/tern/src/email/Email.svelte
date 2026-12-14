<script lang="ts">
	import { getContext, type Snippet } from 'svelte';
	import { templateDocument, type TemplateDocument } from '../server/document.js';
	import { css, defaultDark, setTheme, type DarkColors } from './theme.js';

	let {
		subject,
		preview,
		lang = 'en',
		dir = 'ltr',
		width = 600,
		background = '#f4f4f5',
		color = '#18181b',
		accent = '#18181b',
		font = "-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,Helvetica,Arial,sans-serif",
		dark = true,
		children
	}: {
		/** The subject line: the document's <title>. */
		subject?: string;
		/** The preview text inboxes show after the subject. It isn't shown in the email. */
		preview?: string;
		lang?: string;
		dir?: 'ltr' | 'rtl';
		/** The width of the content, in pixels; it shrinks on narrow screens. */
		width?: number;
		/** The color behind the content. */
		background?: string;
		/** The color of text. */
		color?: string;
		/** The color of links and buttons. */
		accent?: string;
		/** The font stack. Outlook uses its first font that Windows has. */
		font?: string;
		/**
		 * Colors for dark mode, in clients that support it: true for the
		 * defaults, some colors to change them, or false for light only.
		 */
		dark?: boolean | Partial<DarkColors>;
		children: Snippet;
	} = $props();

	const theme = {
		get width() {
			return width;
		},
		get color() {
			return color;
		},
		get accent() {
			return accent;
		},
		get dark() {
			return dark !== false;
		}
	};
	setTheme(theme);

	// The renderer writes <html> and <body> from these.
	function describe(doc: TemplateDocument) {
		Object.assign(doc.html, {
			lang,
			dir,
			'xmlns:v': 'urn:schemas-microsoft-com:vml',
			'xmlns:o': 'urn:schemas-microsoft-com:office:office'
		});
		doc.body.style = `margin:0;padding:0;word-spacing:normal;background-color:${background}`;
		// "light only" stops Apple Mail from changing the colors.
		doc.colorScheme = theme.dark ? 'light dark' : 'light only';
	}
	const doc = getContext<TemplateDocument | undefined>(templateDocument);
	if (doc) describe(doc);

	// Outlook on Windows takes only the first font of a stack.
	const windowsFont = $derived(
		font
			.split(',')
			.filter((f) => !/^(-apple-system|BlinkMacSystemFont|system-ui|ui-[\w-]+)$/i.test(f.trim()))
			.join(',') || 'Arial,sans-serif'
	);

	const mso = $derived(
		'<!--[if mso]><noscript><xml><o:OfficeDocumentSettings><o:PixelsPerInch>96</o:PixelsPerInch></o:OfficeDocumentSettings></xml></noscript>' +
			`<style>table{border-collapse:collapse;mso-table-lspace:0;mso-table-rspace:0}td,th,div,p,a,h1,h2,h3{font-family:${windowsFont}}pre,code{font-family:Consolas,monospace}</style><![endif]-->`
	);

	const colors = $derived(dark === false ? null : { ...defaultDark, ...(dark === true ? {} : dark) });

	// Columns take the full width once they stack; in clients without
	// media queries they keep their own.
	const style = $derived.by(() => {
		let s = `<style>body{margin:0!important;padding:0!important;width:100%!important;-webkit-text-size-adjust:100%}@media (max-width:${width + 23}px){.tern-col{max-width:100%!important}.tern-col-pad{padding-left:0!important;padding-right:0!important}}`;
		const c = colors;
		if (c) {
			s +=
				':root{color-scheme:light dark;supported-color-schemes:light dark}' +
				`@media (prefers-color-scheme:dark){${rules(c, '')}}`;
		}
		s += '</style>';
		// Outlook.com marks what it recolors; Gmail drops a whole <style>
		// with selectors it doesn't know, so these get one of their own.
		if (c) s += `<style>${rules(c, '[data-ogsc] ', '[data-ogsb] ')}</style>`;
		return s;
	});

	function rules(c: DarkColors, fg: string, bg = fg): string {
		const i = '!important';
		return (
			`${bg ? '' : 'body,'}${bg}.tern-bg{background-color:${c.background}${i}}` +
			`${bg}.tern-surface{background-color:${c.surface}${i}}` +
			`${fg}.tern-text{color:${c.color}${i}}` +
			`${fg}.tern-muted{color:${c.muted}${i}}` +
			`${fg}.tern-link{color:${c.accent}${i}}` +
			`${bg}.tern-button{background-color:${c.accent}${i}}${fg}.tern-button{color:${c.accentText}${i}}` +
			`${fg}.tern-border{border-color:${c.border}${i}}` +
			`${bg}.tern-code{background-color:${c.code}${i}}${fg}.tern-code{color:${c.color}${i}}`
		);
	}

	// Fills the preview after the text, so inboxes don't show the start
	// of the email after it.
	const filler = $derived(preview ? '‌ '.repeat(Math.max(0, 140 - preview.length)) : '');
</script>

<svelte:head>
	{#if subject}<title>{subject}</title>{/if}
	<meta name="x-apple-disable-message-reformatting" />
	<meta name="format-detection" content="telephone=no,date=no,address=no,email=no,url=no" />
	{#if colors}<meta name="supported-color-schemes" content="light dark" />{/if}
	{@html mso}
	{@html style}
</svelte:head>

<div role="article" aria-roledescription="email" aria-label={subject} {lang} {dir}>
	{#if preview}
		<div aria-hidden="true" style="display:none;max-height:0;overflow:hidden;mso-hide:all">{preview}{filler}</div>
	{/if}
	<table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0" bgcolor={background} class={colors ? 'tern-bg' : undefined} style="background-color:{background}">
		<tbody>
			<tr>
				<td align="center" style="padding:24px 12px">
					{@html `<!--[if mso]><table role="presentation" align="center" width="${width}" cellpadding="0" cellspacing="0" border="0"><tr><td><![endif]-->`}
					<div class={colors ? 'tern-text' : undefined} style={css(`max-width:${width}px`, 'margin:0 auto', `text-align:${dir === 'rtl' ? 'right' : 'left'}`, `font-family:${font}`, 'font-size:16px', 'line-height:24px', `color:${color}`)}>
						{@render children()}
					</div>
					{@html '<!--[if mso]></td></tr></table><![endif]-->'}
				</td>
			</tr>
		</tbody>
	</table>
</div>
