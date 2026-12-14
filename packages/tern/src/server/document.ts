/**
 * The parts of a template's HTML document outside the component's
 * markup. createTemplateRenderer passes one in the context under
 * templateDocument; a component such as the email's Email fills it in.
 */
export interface TemplateDocument {
	/** Attributes of <html>, such as lang and dir. */
	html: Record<string, string>;
	/** Attributes of <body>. */
	body: Record<string, string>;
	/** The color-scheme meta tag's content; "light dark" when unset. */
	colorScheme?: string;
}

/** The context key of the TemplateDocument. */
export const templateDocument = Symbol.for('tern.template.document');
