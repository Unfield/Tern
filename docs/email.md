# Email layout

Mail clients show HTML differently from browsers. Outlook on Windows draws with Word's engine, which knows no `max-width`, flexbox or padding on links. Gmail removes some CSS and cuts long emails off. Apple Mail and others recolor emails in dark mode. The components in `@ternkit/tern/email` write the HTML that works in all of them: tables for layout, styles inline on each element, and the fallbacks Outlook needs. You write the email as you would a page.

They're for templates in `src/emails/`; see [Email](guide.md#email) for rendering and sending.

## An email

```svelte
<!-- src/emails/Welcome.svelte -->
<script module lang="ts">
	export const preview = { name: 'Ada', link: 'https://acme.example/confirm?t=demo' };
</script>

<script lang="ts">
	import { Button, Column, Email, Heading, Image, Link, Row, Section, Text } from '@ternkit/tern/email';

	let { name, link }: { name: string; link: string } = $props();
</script>

<Email subject="Welcome to Acme, {name}" preview="Confirm your address to get started." accent="#4f46e5">
	<Section background="transparent" align="center" padding="0 0 16px">
		<Image src="https://acme.example/logo.png" alt="Acme" width={96} height={32} align="center" />
	</Section>

	<Section>
		<Heading>Welcome, {name}!</Heading>
		<Text>Confirm your email address and your account is ready.</Text>
		<Button href={link}>Confirm my address</Button>
		<Row>
			<Column>
				<Heading level={3}>Projects</Heading>
				<Text>Start one from a template.</Text>
			</Column>
			<Column>
				<Heading level={3}>Team</Heading>
				<Text>Invite the people you work with.</Text>
			</Column>
		</Row>
		<Text muted size={14} margin="0">
			The button doesn't work? Open <Link href={link}>this link</Link>.
		</Text>
	</Section>

	<Section background="transparent">
		<Text muted size={13} align="center" margin="0">Acme, 1 Main Street, Springfield</Text>
	</Section>
</Email>
```

## Components

**`Email`** is the whole message: put the other components in it. It writes the document around them, centers the content, and sets the defaults the rest use.

| Prop | Default | |
|---|---|---|
| `subject` | none | The subject line. `<svelte:head><title>` works as well. |
| `preview` | none | The text inboxes show after the subject. It isn't shown in the email, and it's padded so the start of the email doesn't follow it. |
| `lang`, `dir` | `en`, `ltr` | The language and direction, for screen readers and right-to-left text. |
| `width` | `600` | The width of the content in pixels. It shrinks on narrow screens. |
| `background` | `#f4f4f5` | The color behind the content. |
| `color` | `#18181b` | The color of text. |
| `accent` | `#18181b` | The color of links and buttons. |
| `font` | system fonts | The font stack. Outlook on Windows uses the first font Windows has. |
| `dark` | `true` | Colors for dark mode: `true` for the defaults, some of `background`, `surface`, `color`, `muted`, `accent`, `accentText`, `border` and `code` to change them, or `false` for light only. |

**`Section`** is a block with a background and padding, such as the card that holds the content, a header or a footer. Props: `background` (white; `transparent` shows the email's background), `padding` (pixels or CSS, `24`), `radius` (`8`), `align`.

**`Row`** and **`Column`** put content side by side. On screens narrower than the email, the columns stack. `Row` takes `columns` (how many, `2`) and `gap` (pixels, `16`); `Column` takes `span` (how many of the row's columns it takes, `1`), `align` and `valign` (`top`). For a wide and a narrow column: `<Row columns={3}>` with `<Column span={2}>` and `<Column>`.

**`Heading`** is `h1` to `h3`. Props: `level` (`1`), `size` (pixels: 26, 21 or 17 by level), `color`, `align`, `margin` (`0 0 16px`).

**`Text`** is a paragraph. Props: `size` (pixels, `16`), `muted` (gray text for notes and footers), `color`, `weight`, `align`, `margin` (`0 0 16px`).

**`Link`**: `href`, `color` (the accent), `underline` (`true`).

**`Button`** is a link that looks like a button: `href`, `background` (the accent), `color` (white), `align` (`left`), `radius` (`8`).

**`Image`**: `src`, `alt` and `width` are required; `height`, `align`, `href` (makes it a link) and `radius` are optional. Use absolute URLs: emails are read away from your site. On narrow screens the image shrinks to fit. Use `alt=""` for decoration.

**`Divider`** is a line: `color`, `spacing` (pixels above and below, `24`).

**`Spacer`** is empty space: `height` (pixels, `24`).

**`Code`** is a block of code, with its spaces and line breaks: `<Code code={snippet} />`. **`CodeInline`** is code within a sentence: `<CodeInline>acme init</CodeInline>`.

Inside `Email`, plain HTML works too. Give it inline styles (`style="…"`) rather than a `<style>` block, since some clients remove those.

## Mail clients

The components are made for Outlook on Windows (2016 and later, and the new Outlook), Outlook on the web and on phones, Gmail on the web and in its apps, Apple Mail on the Mac, iPhone and iPad, Yahoo Mail, and Thunderbird. In detail:

- **Layout** is tables with `role="presentation"`, so screen readers read the content rather than the tables. Every style the layout needs is inline: an email shows correctly in a client that removes `<style>` blocks.
- **Outlook on Windows** gets a fixed-width table around the content and a table cell for each column, in conditional comments that only it reads. A button's padding is on its cell there, so it looks the same, but only its label is clickable. Corners are square.
- **Columns** are inline blocks with a maximum width, so they sit side by side when there's room and stack when there isn't. In clients that read media queries, stacked columns take the full width.
- **Dark mode:** the email declares that it has light and dark colors, and a `<style>` block recolors the components in clients that support `prefers-color-scheme`, such as Apple Mail, and in Outlook on the web. A `Section` with a background of its own keeps its colors, and so does what's on it. A `Text`, `Heading`, `Link` or `Button` with a color of its own keeps it as well. With `dark={false}`, the email asks clients to keep its light colors. Gmail's apps recolor emails themselves; no email can control that.
- **Your own markup** can take part in dark mode with the classes the components use: `tern-text`, `tern-muted`, `tern-link`, `tern-surface`, `tern-border` and `tern-code`.

## Plain text

Every email also has a plain-text version made from its HTML. Links and buttons become `Label (https://…)`, layout tables leave no marks, and the preview text and other hidden elements are left out. `/__tern/emails/<Name>?text` shows it.

## Checks

The preview at `/__tern/emails/<Name>` shows the size of the HTML and warns about what common clients don't show as written:

- HTML over 102 KB, which Gmail cuts off behind a "View entire message" link.
- `display: flex` and `grid`, `position`, CSS custom properties (`var(--…)`), background images and `@import`, in inline styles and `<style>` blocks.
- `<svg>`, `<link rel="stylesheet">`, `<script>`, `<iframe>` and `<form>`.
- Images without `alt` text, or without a `width` attribute.

The components write none of these.
