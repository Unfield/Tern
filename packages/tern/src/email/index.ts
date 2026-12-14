// Components for email templates in src/emails. They write table layouts
// with inline styles, which Outlook, Gmail and Apple Mail all show the
// same way, and add the hooks for dark mode. See docs/email.md.

export { default as Button } from './Button.svelte';
export { default as Code } from './Code.svelte';
export { default as CodeInline } from './CodeInline.svelte';
export { default as Column } from './Column.svelte';
export { default as Divider } from './Divider.svelte';
export { default as Email } from './Email.svelte';
export { default as Heading } from './Heading.svelte';
export { default as Image } from './Image.svelte';
export { default as Link } from './Link.svelte';
export { default as Row } from './Row.svelte';
export { default as Section } from './Section.svelte';
export { default as Spacer } from './Spacer.svelte';
export { default as Text } from './Text.svelte';
export type { DarkColors } from './theme.js';
