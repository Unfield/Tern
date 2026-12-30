<script lang="ts">
	import { Item } from '@ternkit/tern/ui';

	// Every page of the gallery: the header's links, for the native app,
	// whose tab bar has room for five.
	const pages = [
		{ href: '/history', title: 'History', description: 'history.back(), pushState, a sheet with search and alerts that navigate' },
		{ href: '/groups', title: 'Groups', description: 'A dialog with a people field, and a sheet with a form and a bar button' },
		{ href: '/layout', title: 'Layout', description: 'Navigation, app shell, panes, lists, tables' },
		{ href: '/data', title: 'Data', description: 'Charts, stats and a data table' },
		{ href: '/devtools', title: 'Developer tools', description: 'Code, logs, diffs, trees and editors of values' },
		{ href: '/flows', title: 'Flows', description: 'Steppers, checklists and banners' },
		{ href: '/dashboards', title: 'Dashboards', description: 'Filters, usage meters and a heatmap' },
		{ href: '/inspect', title: 'Inspect', description: 'JSON, snippets, a terminal and traces' },
		{ href: '/time', title: 'Time', description: 'An event calendar, durations, relative times, cron and date ranges' },
		{ href: '/apps', title: 'Apps', description: 'Kanban, chat, notifications, swipe rows and pull to refresh' },
		{ href: '/sortable', title: 'Sortable list', description: 'Rows reordered by dragging, the keyboard or a long press, with menus' },
		{ href: '/chat', title: 'Chat', description: 'A long thread, replies, reactions, a composer and rows of their own heights' },
		{ href: '/chat/list', title: 'Chats', description: 'A list of chats with search, an avatar and a compose button in the navigation bar' },
		{ href: '/chat/signin', title: 'Sign in to chats', description: 'A sign-in page that the chat list replaces, with a large title' },
		{ href: '/chat/room', title: 'Chat room', description: 'A room on the whole screen, with the composer at the bottom' },
		{ href: '/chat/swap', title: 'Chat that signs out', description: 'Content that changes in place while the composer has the keyboard' },
		{ href: '/typing', title: 'Typing', description: 'Fields whose surroundings change with the first letter: they keep the keyboard' },
		{ href: '/chat/account', title: 'Account page', description: 'A 100dvh grid that scrolls inside, under the home indicator; fields with values at the end' },
		{ href: '/chat/photos', title: 'Chat with photos', description: 'Photos as bubbles, the platform’s message menu with reactions, Save and Share' },
		{ href: '/chat/big', title: 'Chat with a big photo', description: 'A 2 MB landscape JPEG from a Blob and from its URL, the time over it, saved to Photos from a Blob' },
		{ href: '/chat/members', title: 'Room details', description: 'A 100dvh flex column whose section scrolls under the home indicator, with a Toaster after it' },
		{ href: '/chat/edge', title: 'Chat edge cases', description: 'Long words and URLs, code, a file, many reactions: a thread that never scrolls sideways' },
		{ href: '/people', title: 'People picker', description: 'Several people as chips, searched on a Go endpoint, in a sheet, and keyboard shortcuts' },
		{ href: '/profiles', title: 'Profile cards', description: 'Profile cards with presence and contacts, in a hover card and on a chat’s authors' },
		{ href: '/emoji', title: 'Emoji picker', description: 'A popover, a sheet, a composer, chat reactions and a context menu, in English and German' },
		{ href: '/motion', title: 'Look and motion', description: 'Gradients, shadows, transforms and transitions' },
		{ href: '/sizes', title: 'Sizes', description: 'Every control in every size' },
		{ href: '/rtl', title: 'Right to left', description: 'Hebrew and Arabic sections, and the app mirrored' },
		{ href: '/images', title: 'Images', description: 'PNGs from a Blob and from a URL, and images without a size' },
		{ href: '/html', title: 'HTML controls', description: 'Multiple select, a color input and sharing a file' },
		{ href: '/pages', title: 'Pages', description: 'Page, section and key-value layouts' },
		{ href: '/settings', title: 'Settings', description: 'Grouped lists like iOS Settings: links, switches, fields and the device' },
		{ href: '/account', title: 'Account', description: 'Account, team and billing blocks' },
		{ href: '/auth/signin', title: 'Sign in', description: 'The auth blocks' },
		{ href: '/auth/signup', title: 'Sign up', description: 'Creating an account' },
		{ href: '/auth/consent', title: 'Consent', description: 'Allowing an app access' },
		{ href: '/editor', title: 'Editor', description: 'The code editor' },
		{ href: '/qr', title: 'QR codes', description: 'Showing an invite link as a QR code, and scanning one' },
		{ href: '/toasts', title: 'Toasts', description: 'Stacked toasts in every kind and position, with actions, promises and swipe to dismiss' },
		{ href: '/enhance', title: 'Enhanced forms', description: 'Forms that post in the background, with enhance as an attachment and as an action' }
	];
</script>

<svelte:head><title>More · Tern UI</title></svelte:head>

<h1>More</h1>
<ul class="pages">
	{#each pages as p (p.href)}
		<Item as="li" title={p.title} description={p.description} href={p.href} />
	{/each}
</ul>

<style>
	.pages {
		margin: 0;
		padding: 0;
	}
</style>
