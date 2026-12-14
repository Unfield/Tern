import { describe, expect, test } from 'vitest';
import { createTemplateRenderer, type TemplateResult } from '../server/template.js';
import Fixture from './Fixture.test.svelte';

const renderer = createTemplateRenderer('src/emails', { Welcome: { default: Fixture } });

function render(props: Record<string, unknown> = {}): TemplateResult {
	return JSON.parse(renderer('Welcome', JSON.stringify({ name: 'Ada', ...props }))) as TemplateResult;
}

/** The opening tags in html that match re. */
function tags(html: string, re: RegExp): string[] {
	return [...html.replace(/<!--[\s\S]*?-->/g, '').matchAll(/<[a-z][^>]*>/g)].map((m) => m[0]).filter((t) => re.test(t));
}

describe('email components', () => {
	const { title, html } = render();

	test('the subject is the title', () => {
		expect(title).toBe('Welcome, Ada');
	});

	test('the document has the language, the MSO settings and the color schemes', () => {
		expect(html).toMatch(/^<!doctype html><html lang="de" dir="ltr" xmlns:v="[^"]+" xmlns:o="[^"]+">/);
		expect(html).toContain('<meta name="color-scheme" content="light dark">');
		expect(html).toContain('<meta name="supported-color-schemes" content="light dark"');
		expect(html).toContain('<!--[if mso]><noscript><xml><o:OfficeDocumentSettings>');
		expect(html).toMatch(/<body style="margin:0;padding:0;word-spacing:normal;background-color:#f4f4f5">/);
	});

	test('every table is a layout table', () => {
		const tables = tags(html, /^<table/);
		expect(tables.length).toBeGreaterThan(10);
		for (const t of tables) {
			expect(t).toContain('role="presentation"');
			expect(t).toContain('cellpadding="0"');
			expect(t).toContain('cellspacing="0"');
		}
	});

	test('styles are inline, and Svelte leaves no markers', () => {
		for (const t of tags(html, /^<(p|h1|a|td|img|pre|code)\b/)) {
			if (t === '<td align="center">') continue; // centers an image
			expect(t, t).toContain('style="');
		}
		expect(html).not.toMatch(/<!--\[?!?\d*-->|<!--\]-->|<!---->/);
		expect(html).not.toMatch(/ (class|style)=""/);
	});

	test('the content has a fixed width in Outlook and a maximum elsewhere', () => {
		expect(html).toContain('<!--[if mso]><table role="presentation" align="center" width="600"');
		expect(html).toContain('max-width:600px;margin:0 auto');
		expect(html).toContain('<!--[if mso]></td></tr></table><![endif]-->');
	});

	test('the preview text is hidden and padded', () => {
		expect(html).toMatch(/<div aria-hidden="true" style="display:none;[^"]*mso-hide:all">Your account is ready(‌ )+<\/div>/);
	});

	test('the button pads its cell for Outlook and its link elsewhere', () => {
		const [cell] = tags(html, /class="tern-button"/);
		expect(cell).toMatch(/^<td bgcolor="#18181b"/);
		expect(cell).toContain('mso-padding-alt:12px 24px');
		expect(html).toMatch(/<a href="https:\/\/example.com\/confirm\?t=1" class="tern-button" style="display:inline-block;padding:12px 24px;[^"]*">Confirm your email<\/a>/);
	});

	test('columns stack: inline blocks with a maximum width, and cells for Outlook', () => {
		const cols = tags(html, /class="tern-col"/);
		expect(cols).toHaveLength(4);
		// The card is 600 wide with 24px padding: 552 for the row.
		expect(cols[0]).toContain('display:inline-block;width:100%;max-width:276px');
		expect(cols[2]).toContain('max-width:368px');
		expect(cols[3]).toContain('max-width:184px');
		expect(html).toContain('<!--[if mso]><td width="276" valign="top"><![endif]-->');
		expect(html).toContain('<td class="tern-col-pad" style="padding:0 8px 0 0px">');
		expect(html).toContain('<td class="tern-col-pad" style="padding:0 0px 0 8px">');
		expect(html).toContain('@media (max-width:623px){.tern-col{max-width:100%!important}');
	});

	test('images have their size, alt text and no border', () => {
		const [img] = tags(html, /^<img/);
		expect(img).toContain('alt="Acme"');
		expect(img).toContain('width="120"');
		expect(img).toContain('height="32"');
		expect(img).toContain('display:block');
		expect(img).toContain('border:0');
	});

	test('code keeps its line breaks', () => {
		expect(html).toContain('>acme init\n  --name demo</pre>');
	});

	test('dark mode restyles the theme colors, but not colors of your own', () => {
		expect(html).toContain('@media (prefers-color-scheme:dark){body,.tern-bg{background-color:#111113!important}');
		expect(html).toContain('[data-ogsc] .tern-text{color:#f4f4f5!important}');
		expect(html).toMatch(/<p class="tern-text"[^>]*>Left/);
		expect(html).toMatch(/<p class="tern-muted"[^>]*>You get this/);
		// The colored section and what's on it keep their colors.
		expect(html).toMatch(/<table [^>]*bgcolor="#fee2e2" style="background-color:#fee2e2;[^"]*">/);
		expect(html).toMatch(/<p style="[^"]*color:#18181b[^"]*">On a colored background/);
		expect(html).toMatch(/<p style="[^"]*color:#991b1b[^"]*">Alert/);
	});

	test('without dark mode, there are no hooks and Apple Mail keeps the light colors', () => {
		const light = render({ dark: false }).html;
		expect(light).toContain('<meta name="color-scheme" content="light only">');
		expect(light).not.toContain('prefers-color-scheme');
		expect(light).not.toMatch(/class="tern-(text|surface|button|bg)/);
	});
});
