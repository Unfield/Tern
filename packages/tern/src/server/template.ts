import type { Component } from 'svelte';
import { render } from 'svelte/server';

/** A template component module from src/emails or src/pdfs. */
export interface TemplateModule {
	default: Component<any>;
	/** Props for the preview page under tern dev. */
	preview?: Record<string, unknown>;
}

export interface TemplateResult {
	/** The text of the <title>: an email's subject, a PDF's title. */
	title: string;
	html: string;
	error?: string;
}

const entities: Record<string, string> = { '&amp;': '&', '&lt;': '<', '&gt;': '>', '&quot;': '"', '&#39;': "'", '&#x27;': "'" };

function decode(s: string): string {
	return s.replace(/&(amp|lt|gt|quot|#39|#x27);/g, (m) => entities[m] ?? m);
}

/**
 * Creates the function Go calls to render the templates in dir (emails
 * or PDFs): a component's markup becomes the body, its <svelte:head> the
 * head, and its <title> the title.
 */
export function createTemplateRenderer(dir: string, templates: Record<string, TemplateModule>) {
	return (name: string, propsJSON: string): string => {
		if (name === '') {
			// The list of templates and their preview props, for the dev preview.
			return JSON.stringify(Object.fromEntries(Object.entries(templates).map(([n, m]) => [n, m.preview ?? {}])));
		}
		const mod = templates[name];
		if (!mod) return JSON.stringify({ title: '', html: '', error: `no template named ${name} in ${dir}` } satisfies TemplateResult);
		const props = JSON.parse(propsJSON || '{}') as Record<string, unknown>;
		const out = render(mod.default, { props });
		const match = /<title>([\s\S]*?)<\/title>/.exec(out.head);
		const title = match ? decode(match[1]!.trim()) : '';
		const head = out.head.replace(/<!--[\s\S]*?-->/g, '');
		const body = out.body.replace(/<!--[\s\S]*?-->/g, '');
		const html =
			'<!doctype html><html><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">' +
			'<meta name="color-scheme" content="light dark">' +
			head +
			'</head><body>' +
			body +
			'</body></html>';
		return JSON.stringify({ title, html } satisfies TemplateResult);
	};
}
