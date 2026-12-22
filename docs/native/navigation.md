# Pages and navigation

A Tern app with pages (`src/routes`) runs natively as it is: each page becomes a native screen on a navigation stack, links push and pop screens, and `tern.json` can add a tab bar. This page covers how routes map to screens, what decides the titles, and how to put links into the navigation bar.

## Routes become screens

Without `src/native.js`, the native build generates an entry (`.tern/native/entry.js`) that starts the **native router** on the app's route tree, the client manifest that `tern gen` writes (`tern native dev` and `build` run it first). The native router has the same exports as the web router, and the native build swaps it in wherever `@ternkit/tern` is imported: in the app, in Tern UI and in Tern itself.

The app is a stack of screens: a `UINavigationController` on iOS, the host's own stack on Android. Each screen is one page with its layouts, mounted on a root of its own, with its own views, layout and scroll offset. Its data comes from the server the same way client-side navigation gets it on the web, or from the page cache when the server can't be reached (see [Data, forms and sign-in](data.md)). A page that needs no server renders on the device, without a request (see [Pages without a server](#pages-without-a-server)).

| What happens | Native |
|---|---|
| The app starts | It opens `/` (with tabs, the first tab's path) and follows the server's redirects: a signed-out user sent to `/login?next=%2F` starts on the sign-in page. Without the server, it opens with the data it had last (see [When the server can't be reached](data.md#when-the-server-cant-be-reached)). |
| A tap on `<a href>` to another path, or `goto(path)` | Pushes a screen. The back button and the back swipe (iOS) or the system back gesture (Android) pop it. |
| A link or `goto` to the same path with another query (`?show=read`) | Renders the page in place, on the same screen. |
| `goto(url, { replaceState: true })`, or a link inside an element with `data-tern-replacestate` | Renders the page in place. |
| A link to a path that is lower in the stack | Pops back to that screen and renders it. |
| A redirect from `load` | Takes the place of the page it came from (up to 20 redirects). |
| A redirect after a form action (`303` to `/`) | Pops back to that page if it is lower in the stack, else replaces the screen that posted. With tabs, a redirect to a tab's page shows that tab. |
| Back (button or gesture) | Pops the screen. A screen that a form action made stale loads its data again when it is shown. |
| A link to another site, or with `target="_blank"` or `rel="external"`, or `goto` to another origin | Opens in the system browser. |
| A link with `download` to the app's server or an object URL | Opens the file in the system's preview, as [`openFile`](device-apis.md#opening-a-file) does. |
| A link to `#fragment` | Does nothing. |

"The same path" compares the path and the query; the fragment is ignored. A redirect to another site from `load` opens the system browser too.

`goto`, `invalidate`, `invalidateAll`, `preloadData`, `applyAction`, `page`, `navigating`, `beforeNavigate`, `afterNavigate` and `onNavigate` come from `@ternkit/tern` as on the web, with these differences:

- Every screen of the stack has its own `page`: a component reads the `page` of the screen it is on (its `url`, `params`, `route`, `data`, `form`, `status` and `error`), so a page below the one on top keeps showing its own URL. Code that runs outside a component (a module, a timer) reads the top screen's.
- `invalidate(key)` reloads every load of the page on top, not only those that depend on `key`. `invalidateAll()` reloads the page on top and marks the screens below stale, so they load again when they are shown.
- `preloadData` fetches the data, and a navigation to the same path and query in the next 10 seconds uses it instead of asking again, as on the web. A finger down on a link preloads its page while the tap finishes, as a press does in a mobile browser; `data-tern-preload="off"` on the link or an ancestor stops it. A form action or `invalidateAll()` drops what was preloaded.
- Going back with the back button or gesture runs `afterNavigate` (type `popstate`) but not `beforeNavigate`, so it can't be canceled.
- `location.href = '/x'` and `location.assign` navigate with `goto`, `location.replace` with `replaceState`, and `location.reload()` is `invalidateAll()`.
- `history` works on the app's stacks; see [The history global](#the-history-global).

### The history global

`history` is there natively too, for code written for the browser, such as a Back button in a page's own header. The app's history is the stack of the tab shown, then the sheets and full-screen pages presented over it, screen by screen:

| Call | Native |
|---|---|
| `history.back()`, `history.go(-1)` | Pops the screen on top, as the back button does. On the first screen of a sheet or full-screen page it closes it. On a stack's first screen there is nothing to go back to, and it does nothing. |
| `history.go(-n)` | Goes back n entries at once, closing what was presented over the screen it lands on. Further back than there is history, it does nothing, as in a browser. |
| `history.go(0)`, `history.go()` | `invalidateAll()`, as a reload. |
| `history.forward()`, `history.go(n)` with n > 0 | Nothing: an app has no forward. |
| `history.pushState(state, '', url)` | Adds an entry to the screen on top without loading its page: `page.url` and `page.state` change (as with SvelteKit's shallow routing), and `history.back()` returns to the entry before, without a navigation. `url` is relative to the page and optional; another origin is ignored. |
| `history.replaceState(state, '', url)` | Changes the entry the screen on top shows, the same way. |
| `history.state` | The screen's state: what `pushState` or `replaceState` set, else `goto`'s `state` (`{}` without one). |
| `history.length` | The entries there are to go back through, the one shown included. |
| `history.scrollRestoration` | Kept, without effect: each screen keeps its own scroll position. |

Going back with `history.back()` runs `beforeNavigate` (type `popstate`), which may cancel it, then `afterNavigate`, as the browser's Back does for the web router. Every way back, the back button and gesture too, fires `popstate` on `window` with the entry's state. The back button and gesture pop the whole screen, with the entries `pushState` added to it. A navigation that renders on a screen (`goto` with `replaceState`, a link to the same path with another query) drops that screen's added entries.

The gallery's History page (`examples/ui/src/routes/history`) uses all of it: a button that pushes entries, a Go back button, and a sheet whose Cancel calls `history.back()`.

## Pages without a server

A page whose route needs nothing from the server renders on the device: the router matches its path, fills in `page.params`, `page.route` and `page.url`, and renders it with empty `data`, with no request. It works offline and on the app's first start, before any page was cached; tabs, the stack, deep links and back work as for other pages.

A route needs its server when any of these is true; `tern gen` decides it from the route tree and writes every route, in the server's matching order, to `.tern/generated/native-routes.js`:

- the page has a `Load` or `Actions` (`page.server.go`), or is an endpoint;
- one of its layouts has a `LayoutLoad`;
- an Access rule of its own or from a directory above is `kit.SignedIn` or `kit.Permission(…)`.

A `page.server.go` with only `var Access = kit.Public` needs no server. Such a page keeps its data in the app (`localStorage`, [secure storage](modules.md#secure-storage), a [native module](modules.md)) and reaches servers with `fetch`.

| Path | With `mobile.server` | Without a server |
|---|---|---|
| Matches a page that needs no server | Renders on the device | Renders on the device |
| Matches a page that needs the server | Asks the server, as before | The error page: "This page needs the app's server" (`tern native build` refuses such an app) |
| Matches a parameter with the app's own matcher (`id.param.slug` with `kit.WithMatcher`) | Asks the server, which runs the matcher | Renders on the device; only `integer` and `uuid` run on the device |
| Matches no route | Asks the server (an endpoint, a redirect, or its 404) | The error page with 404 |

What runs only on the server doesn't run for a page rendered on the device: server hooks (`kit.WithHook`), redirects that middleware makes, and `env` from the server. With `src/locales`, the page gets the locale shown before, else the phone's first language the app has, else the default locale.

`mobile.server` is optional: an app whose pages all render on the device builds and runs without one, and `tern native dev` gives it none (see [The app's server](app-config.md#the-apps-server)). `examples/native-offline` is such an app: notes in `localStorage`, IDs from `crypto.randomUUID()`, two tabs and a page per note.

An app with its own `src/native.js` passes the table itself:

```js
import { createNativeRouter } from '@ternkit/tern/native';
import * as manifest from '../.tern/generated/manifest.js';
import { routes } from '../.tern/generated/native-routes.js';

createNativeRouter(manifest, { routes });
```

Without `routes`, every page asks the server, as in earlier versions.

## Titles

The first screen of a stack has a large title; pushed screens have a small one. Where the title comes from:

- **A stack's first screen uses the page's first `<h1>` as its large title**, and the page doesn't draw that `<h1>` natively: the bar shows it, as an iOS app would. A screen whose navigation bar is inline, hidden or transparent (see [The navigation bar](#the-navigation-bar)) keeps its `<h1>` in the page and draws it there. Nothing in the page needs to change; the web keeps its heading where it is.
- **Other screens, and a first screen without an `<h1>`, use the page's `<svelte:head><title>`**, without the app's name: with `mobile.name` set to `Shelf`, `Your shelf · Shelf` shows as `Your shelf`. A ` · `, ` | `, ` - `, ` – ` or ` — ` before the name is dropped. If a layout and its page both have a `<title>`, the page's wins.

A pushed page's `<h1>` stays in the page, where it is usually more than a title (Shelf's link page shows the link's title and its address under it). A first screen with neither an `<h1>` nor a `<title>` shows no title.

Why the `<h1>`: it is what the page calls its heading, and it needs nothing extra in the markup. The `<title>` is usually written for a browser tab, but it is the right short name for a pushed screen.

## Tabs

An app with pages gets a tab bar from `tern.json`:

```json
{
  "mobile": {
    "tabs": [
      { "path": "/", "title": "Shelf", "icon": "books.vertical" },
      { "path": "/search", "title": "Search", "icon": "magnifyingglass" }
    ]
  }
}
```

Each tab has a navigation stack of its own (a `UITabBarController` tab on iOS, the host's bottom bar on Android). `icon` is an SF Symbol's name; on Android the host draws the matching Material icon (see [iOS and Android](platforms.md)). `path` must start with `/`, and `title` is required.

- The first tab opens at the start; another tab opens its page the first time it is shown.
- Navigation stays in the tab it happens in, with two exceptions: a link or `goto` to another tab's page (its path, and its query if the tab's path has one) that isn't in the current stack shows that tab, popped to its first screen; and a form action's redirect to a tab's page (after signing in, say) does the same, also in the tab the form is in.
- A tab whose stack a form action made stale loads again when it is shown.
- In `tern native dev`, a reload keeps every tab's stack and the tab shown.

### Hiding the tab bar

A page that needs the whole screen, such as an editor or a chat, hides the tab bar with `data-native-tabs="hidden"` on any element of its screen, usually the root of a layout, so that every page under it does:

```svelte
<!-- src/routes/notes/+layout.svelte -->
<script>
  let { children } = $props();
</script>

<div data-native-tabs="hidden">
  {@render children()}
</div>
```

The bar leaves with the screen it was under, as UIKit's `hidesBottomBarWhenPushed` does: on a push it slides away to the side together with the screen that is covered, and on Back it comes back with that screen, following the finger during the edge swipe on iOS (a swipe that is cancelled leaves it hidden). Screens pushed above a screen without the bar don't have it either, until the user goes back below that screen. The new screen is laid out for the room the bar leaves from its first frame: `vh` and elements fixed at the bottom reach down to the screen's bottom edge. Removing the attribute, or any other value, shows the bar again. Browsers ignore it, and an app without tabs has nothing to hide.

The tabs are in `tern.json` rather than in a layout because they belong to the app, not to a page: the web has no tab bar to derive them from, the host needs them before the first page loads, and the `mobile` section is where the app's other native settings are. The web output doesn't change.

### The navigation bar

A screen has a navigation bar with its title, its back button and its [bar items](#navigation-bar-items). A page with a design of its own, such as a hero image or its own heading, changes it with `data-native-navbar` on any element of its screen:

| Value | The screen |
|---|---|
| `visible` | Has the bar, as by default: a large title on a stack's first screen, a small one on the others. |
| `inline` | Has the bar with a small title on every screen, a stack's first one too: the title is the page's `<title>`, as a pushed screen's, and the first `<h1>` stays in the page. |
| `hidden` | Has no bar. The page runs up to the top of the display, under the status bar (and the Dynamic Island), as in an app without a bar, and its first `<h1>` stays in the page. Going back still works: the edge swipe on iOS, the Back gesture and button on Android, and `history.back()`. |
| `transparent` | Has a bar without a background or a title: only the back button and the bar items, over the page, which runs underneath it up to the top of the display. It has no background while the page is at its top and gets the bar's once content scrolls under it (iOS 26 and later: the system's top edge effect), as UIKit's scroll edge appearance does; the status bar above a hidden screen does the same. The page's first `<h1>` stays in the page. |

```svelte
<!-- src/routes/profile/+page.svelte -->
<div class="hero" data-native-navbar="transparent">
  <h1>{user.name}</h1>
</div>

<style>
  .hero {
    /* The status bar and the bar's buttons cover the top: keep the text clear of them. */
    padding-top: calc(env(safe-area-inset-top) + 12px);
  }
</style>
```

`env(safe-area-inset-top)` is how far the system's bars reach into the page: on a transparent screen the status bar and the transparent bar, on a hidden one the status bar alone (with the Dynamic Island's area), and `0` on other screens, whose page starts below the bar. A hidden screen's header keeps its text clear of the status bar with `padding-top: env(safe-area-inset-top)`, and its background runs up behind it. The status bar's icons follow the app's appearance (dark icons in light mode). `env(safe-area-inset-right)`, `-bottom` and `-left` are `0`: the page is laid out between the system's bars at the sides and the bottom. In a browser, `env()` takes the browser's own values.

`mobile.navbar` in `tern.json` sets the default for every screen (`visible`, `inline`, `hidden` or `transparent`; see [App config](app-config.md#keys)), and a screen's attribute overrides it. If a screen has several, the last one in the page wins.

### A page with a header of its own

A page that draws its own header, such as a chat room with the other person's picture and name, would show its title twice under the navigation bar: once in the bar, large on a stack's first screen, and once in its header. Choose one:

- **The page's header only:** `data-native-navbar="hidden"` on its root. The header keeps its text clear of the status bar with `padding-top: env(safe-area-inset-top)`. The back swipe from the screen's edge still goes back on iOS, and Back on Android; a back link in the header (`<a href="/chats">`, or a button that calls `history.back()`) does it from a tap.
- **The bar, with the header's actions in it:** keep the bar and give it the header's buttons with [`data-native-bar`](#navigation-bar-items): a call button and a "…" menu become bar buttons with SF Symbols, and the in-page header is hidden in the app with `@media (display-mode: native)`. This is what a native chat app looks like; see the example below.
- **The bar, with a small title:** `data-native-navbar="inline"`, for a page whose header is more than a title (a search field, filters) and that wants the bar's back button and items.
- **Every screen at once:** `"navbar": "hidden"` or `"inline"` in `mobile`, and `data-native-navbar="visible"` on the screens that want the bar as before.

```svelte
<!-- src/routes/chats/[id]/+page.svelte -->
<div class="room" data-native-navbar="hidden" data-native-tabs="hidden">
  <header>
    <a href="/chats" aria-label="Back">‹</a>
    <img src={data.room.avatar} alt="" />
    <strong>{data.room.name}</strong>
  </header>
  <!-- the messages, the composer -->
</div>

<style>
  header {
    padding-top: calc(env(safe-area-inset-top) + 8px);
  }
</style>
```

The same room with its actions in the navigation bar: the bar shows the page's `<title>`, a back button, the video and call buttons and a "…" menu (a `UIMenu` on iOS, a popup menu on Android), and the web keeps its header:

```svelte
<svelte:head><title>{data.room.name}</title></svelte:head>

<div class="room" data-native-tabs="hidden">
  <header>
    <a href="/chats" aria-label="Back">‹</a>
    <strong>{data.room.name}</strong>
    <div data-native-bar>
      <button aria-label="Video call" data-native-icon="video" onclick={video}>Video</button>
      <button aria-label="Call" data-native-icon="phone" onclick={call}>Call</button>
    </div>
    <div data-native-bar="menu" data-native-icon="ellipsis.circle">
      <button onclick={mute}>Mute</button>
      <button onclick={search}>Search</button>
      <button data-native-role="destructive" onclick={leave}>Leave room</button>
    </div>
  </header>
  <!-- the messages, the composer -->
</div>

<style>
  @media (display-mode: native) {
    header { display: none; }
  }
</style>
```

The UI gallery's Chat room page (`examples/ui/src/routes/chat/room`) is this page.

Pushing or going back between a screen with a bar and one without slides the bar away or back with the push, as the platform's own apps do. Sheets take `hidden` too; a sheet's bar is never transparent. Browsers ignore the attribute.

## Sheets and full-screen pages

A link with `data-native-presentation="sheet"` or `"fullscreen"` opens its page over the one shown instead of pushing it, with a navigation stack of its own:

```svelte
<div data-native-bar>
  <a href="/compose" aria-label="New note" data-native-icon="square.and.pencil" data-native-presentation="sheet">New</a>
</div>
```

`goto` does the same with its `presentation` option:

```ts
import { goto } from '@ternkit/tern';

await goto('/compose', { presentation: 'fullscreen' });
```

The attribute works on the link or any element around it. In the presented stack:

- Links push onto it, as in a tab; a link with the attribute presents another one over it.
- Back from its first screen closes it. A sheet also closes when the user swipes it down; a full-screen page's first screen has a close button in the navigation bar.
- Navigating to a page that is in a stack below (`goto('/')` after saving, a Cancel link to the page under it) closes what was presented over that page and returns to it, without a new screen. A page of another tab closes it and shows that tab, as from any page.
- The tab bar isn't shown.

On iOS a sheet is a page sheet (`.pageSheet`) and a full-screen page covers the screen (`.fullScreen`); neither has a large title. Android has no sheet of this kind in the platform without AndroidX: both slide up over the whole screen, and the system back gesture closes them as it goes back anywhere else.

Browsers ignore the attribute and the option: the link navigates as any link, so the page should work as a page of its own too, as `/compose` in `examples/native-offline` does.

## Navigation bar items

An element with `data-native-bar` puts its links and buttons into the screen's navigation bar and isn't drawn in the page natively. Browsers ignore the attribute.

| Attribute | Native |
|---|---|
| `data-native-bar` | Each link or button inside is a bar button, on the trailing side, in document order. On a link or button itself, that element is the bar button. |
| `data-native-bar="leading"` | The same, on the leading side. On Android leading items show at the end of the bar, before the others, since the bar's start holds the back arrow and the title. |
| `data-native-bar="menu"` | One bar button with a menu of the links and buttons. The element's other text is the menu's title, and `data-native-icon` the button's SF Symbol (default `ellipsis.circle`). A menu with one item and no other text is a plain bar button. |

A menu can be structured, as a `UIMenu` and Android's overflow menu are:

| Markup inside `data-native-bar="menu"` | Native |
|---|---|
| `<hr>` (or `role="separator"`) | Parts the items into groups with a line between them (iOS: inline `UIMenu`s; Android: menu groups with dividers). |
| `<div role="group">` | Its items are one group. |
| A nested `data-native-bar="menu"` or `role="menu"`, labeled by its `aria-label` or its own text | A submenu, with `data-native-icon` as its symbol. |
| `role="menuitemcheckbox"` or `role="menuitemradio"` with `aria-checked="true"` | A checked item (a checkmark on iOS, a checkbox or radio button on Android). The page updates `aria-checked` in its click handler; the menu shows the new state the next time it opens. |
| `data-native-icon` on an item | The SF Symbol beside the item's label (a Material icon on Android). |

```svelte
<div data-native-bar="menu">
  <button data-native-icon="magnifyingglass" onclick={search}>Search</button>
  <button role="menuitemcheckbox" aria-checked={pinned} data-native-icon="pin" onclick={pin}>Pin</button>
  <div role="menu" aria-label="Notifications" data-native-icon="bell">
    {#each ['All', 'Mentions', 'Muted'] as n (n)}
      <button role="menuitemradio" aria-checked={notify === n} onclick={() => (notify = n)}>{n}</button>
    {/each}
  </div>
  <hr />
  <button data-native-role="destructive" data-native-icon="rectangle.portrait.and.arrow.right" onclick={leave}>Leave room</button>
</div>
```

On the web this is markup like any other: style it as the page's own menu or row of buttons.

What counts as an item: an `<a href>`, a `<button>`, an `<input type="submit|button|reset">`, or an element with a click listener. An item is labeled by its `aria-label`, else its text; with `data-native-icon="name"` it shows that SF Symbol instead (Android draws a Material icon for the names in [Icons](platforms.md#icons)). A disabled button is a disabled item, and `data-native-role="destructive"` makes a menu's item red. A tap on an item is a click on its element: a link navigates, a submit button submits its form.

An item with `data-native-avatar` is a round picture, such as the signed-in user's: the first `<img>` inside the item, or the attribute's value as initials on a circle while there is no image (`data-native-avatar="AL"`; an empty value takes the initials of the label). The circle has the page's colors for it: the background and text color of the first element inside the item that has a background, such as `Avatar`'s circle; with `data-native-color="#0f766e"` on the item, that color on a light tint of it; else the item's own text color. The initials shrink to fit the circle. It is still a button labeled by its `aria-label`, and a tap is a click on its element:

```svelte
<a href="/account" aria-label="Ada Lovelace" data-native-bar="leading" data-native-avatar="AL">
	<Avatar src={user.photo} name="Ada Lovelace" />
</a>
```

## Search in the navigation bar

An `<input>` with `data-native-search` is the screen's search field in the navigation bar: a `UISearchController` under the title on iOS, a search field under the toolbar on Android. The input itself isn't drawn natively; on the web it is an ordinary input, so put it where a search field fits in the page. An element around an input works too: the first input inside it is the field.

```svelte
<script lang="ts">
	let query = $state('');
	const shown = $derived(chats.filter((c) => c.name.toLowerCase().includes(query.toLowerCase())));
</script>

<input type="search" data-native-search placeholder="Search" aria-label="Search chats" bind:value={query}
	onsearch={() => console.log('searched for', query)} />
```

| Web input | Native search field |
|---|---|
| `placeholder` | The field's placeholder. |
| `aria-label` | What VoiceOver and TalkBack read for the field (else the placeholder). |
| `value` | The field's text, also when script sets it. |
| `input` event | Every change as the user types; `bind:value` follows it. |
| `search` event | The Search key, and clearing the field (its clear or Cancel button), as a browser's `<input type="search">` fires it. A `keydown` for Enter comes before it, so a form's handlers see it too. |
| `focus`, `blur` | The field starts and ends editing. |

One search field a screen: the first one counts. The field stays visible while the page scrolls.

While the user searches, the navigation bar and its items stay in a sheet or a full-screen page, as in a people picker whose Cancel and Add stay tappable; on other screens the bar moves away and the field takes its place, as in Messages. `data-native-search-bar` on the input or on the element with `data-native-search` chooses either way: `"visible"` keeps the bar (`hidesNavigationBarDuringPresentation = false`), `"hidden"` moves it away. On Android the toolbar and its actions always stay above the field. A screen with `data-native-navbar="hidden"` has no bar, so no search field either. A host test types into it with `search:Text`, and `search:Text\n` also presses Search (see [Host tests](development.md#host-tests)).

A chat list with the account on the leading side, a compose button on the trailing side and a search field:

```svelte
<svelte:head><title>Chats</title></svelte:head>

<header>
	<a href="/settings" aria-label="Ada Lovelace" data-native-bar="leading" data-native-avatar="AL">
		<Avatar src="/avatar.png" name="Ada Lovelace" />
	</a>
	<h1>Chats</h1>
	<a href="/chat/new" aria-label="New chat" data-native-bar data-native-icon="square.and.pencil">New chat</a>
</header>
<input type="search" data-native-search placeholder="Search" aria-label="Search chats" bind:value={query} />

<style>
	@media (display-mode: native) {
		header { display: none; }
	}
</style>
```

The gallery's [chat list](../../examples/ui/src/routes/chat/list/+page.svelte) is this page.

The element can sit anywhere in a layout or a page; its items belong to the screen that renders it, and they follow it when it changes (signed in, signed out). Shelf's account links are a `<nav>` in the layout's header:

```svelte
<nav aria-label="Account" data-native-bar="menu" data-native-icon="person.crop.circle">
	{#if data.user}
		<span class="who">{data.user.name}</span>
		<form method="POST" action="/logout"><Button type="submit">Sign out</Button></form>
	{:else}
		<a href="/login">Sign in</a>
	{/if}
</nav>
```

Natively this is one button with the person icon in the bar; its menu has the user's name as its title and "Sign out" as its item, which posts the form.

## The web header in the app

The navigation bar shows the screen's title, the tab bar the app's sections, and the bar items the account links, so an app's own top bar would repeat them. Hide or slim it natively with `@media (display-mode: native)`. Tern Native matches that query and browsers never do (`native` isn't a display mode they know), so the web output doesn't change:

```css
@media (display-mode: native) {
	header { display: none; }
	main { margin-top: 1rem; }
}
```

Links back to a list, such as "← Notes" on a detail page, go the same way: the bar has a back button. Elements inside a hidden header still count for `data-native-bar`. A component that differs a lot natively can have a `.native.svelte` variant instead (see [iOS and Android](platforms.md)).

## A complete example

A list and a detail page with tabs, a bar button and a web header that the app hides. This is the shape of the `tern new -template native` starter, trimmed.

`tern.json`:

```json
{
  "mobile": {
    "name": "Notes",
    "bundleId": "com.example.notes",
    "server": "http://127.0.0.1:5173",
    "tabs": [
      { "path": "/", "title": "Notes", "icon": "list.bullet" },
      { "path": "/about", "title": "About", "icon": "doc.text" }
    ]
  }
}
```

`src/routes/+layout.svelte`:

```svelte
<script lang="ts">
	import { page } from '@ternkit/tern';
	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();
</script>

<header>
	<nav aria-label="Main">
		<a href="/" aria-current={page.url.pathname === '/' ? 'page' : undefined}>Notes</a>
		<a href="/about" aria-current={page.url.pathname === '/about' ? 'page' : undefined}>About</a>
	</nav>
</header>

<main>
	{@render children()}
</main>

<style>
	header { display: flex; gap: 1rem; padding: 1rem; border-bottom: 1px solid #ddd; }
	main { max-width: 40rem; margin: 2rem auto; padding: 0 1rem; }
	/* The tab bar and the navigation bar replace the header in the app. */
	@media (display-mode: native) {
		header { display: none; }
		main { margin-top: 1rem; }
	}
</style>
```

`src/routes/page.server.go`:

```go
package routes

import "github.com/Unfield/Tern/kit"

var Access = kit.Public

type Note struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
}

type Data struct {
	Notes []Note `json:"notes"`
}

func Load(ctx *kit.Ctx) (Data, error) {
	return Data{Notes: []Note{{1, "Groceries"}, {2, "Ideas"}}}, nil
}
```

`src/routes/+page.svelte`, the Notes tab's first screen. Its `<h1>` is the large title, and the "New" link is a bar button with an icon:

```svelte
<script lang="ts">
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
</script>

<svelte:head>
	<title>Notes</title>
</svelte:head>

<h1>Notes</h1>

<div data-native-bar>
	<a href="/new" aria-label="New note" data-native-icon="square.and.pencil">New</a>
</div>

<ul>
	{#each data.notes as note (note.id)}
		<li><a href="/notes/{note.id}">{note.title}</a></li>
	{/each}
</ul>
```

`src/routes/notes/id.param.integer/page.server.go` and `+page.svelte`, a pushed screen titled by its `<title>`:

```go
package note

import (
	"strconv"

	"github.com/Unfield/Tern/kit"
)

var Access = kit.Public

type Data struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
}

func Load(ctx *kit.Ctx) (Data, error) {
	id, _ := strconv.Atoi(ctx.Param("id"))
	if id < 1 || id > 2 {
		return Data{}, kit.NotFound()
	}
	return Data{ID: id, Title: []string{"", "Groceries", "Ideas"}[id]}, nil
}
```

```svelte
<script lang="ts">
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
</script>

<svelte:head>
	<title>{data.title} · Notes</title>
</svelte:head>

<p class="back"><a href="/">← Notes</a></p>
<h1>{data.title}</h1>

<style>
	@media (display-mode: native) {
		.back { display: none; }
	}
</style>
```

In a browser this is an ordinary two-page site. In the app, the Notes tab opens with "Notes" as its large title and a pencil button in the bar; a tap on a note pushes a screen titled "Groceries" (the app's name is dropped from the `<title>`), with the note's `<h1>` in the page and a back button in the bar.

## Deep links

A link from outside the app opens the matching route, both when it launches the app and when the app is already running. Three kinds of link are supported, set in `tern.json`'s `mobile` section:

```json
{
  "mobile": {
    "bundleId": "com.example.shelf",
    "scheme": "shelf",
    "links": ["shelf.example.com"],
    "ios": { "team": "ABCDE12345" },
    "android": { "certFingerprints": ["14:6D:E9:83:C5:73:06:50:D8:EE:B9:95:2F:34:FC:64:16:A0:83:42:E6:1D:BE:A8:8A:04:96:B2:3F:CF:44:E5"] }
  }
}
```

- **The app's URL scheme** (`scheme`): `shelf://books/3` opens `/books/3`. The build registers it in `Info.plist` (`CFBundleURLTypes`) and as an Android intent filter. Any app or web page can open such a link, so treat what it carries as untrusted input. `schemes` adds more, such as an OAuth callback scheme; their links open routes the same way, except a sign-in's callback while [`openAuthSession`](device-apis.md#signing-in-with-a-browser) waits for it.
- **Universal links on iOS** (`links`): `https://shelf.example.com/books/3` opens `/books/3` in the app instead of Safari. The release build adds the domains to the Associated Domains entitlement (`applinks:shelf.example.com`); the provisioning profile must allow Associated Domains, which `tern native build` checks. `*.example.com` covers the subdomains.
- **App Links on Android** (`links`): the same https links, through a verified intent filter (`android:autoVerify="true"`).

The path keeps its query and fragment. With tabs, a link opens in the tab it belongs to:

- A link to a tab's own path (`shelf://search`) shows that tab, popped to its first screen.
- A link under a tab's path (`shelf://search/saved/3` with a tab at `/search`) shows that tab, popped to its first screen, and pushes the link's page on it, so back goes to the tab's page. The tab with the longest matching path wins, by whole segments (`/searching` isn't under `/search`), and a tab's query must match when it has one.
- A tab at `/` doesn't count as a prefix, as it would take every link: any other link is pushed on the tab shown, as `goto()` would.

A link that launches the app waits for the first screen, then opens the same way. Without tabs, a link is pushed on the stack. To open a link elsewhere, handle it in `onOpenURL` (below) and call `goto()` yourself.

### What the server must serve

iOS and Android open a domain's links in the app only after the domain says the app may: iOS reads `https://<domain>/.well-known/apple-app-site-association`, Android `https://<domain>/.well-known/assetlinks.json`. A Tern server serves both from the same `tern.json`, at the domain's root, with `Content-Type: application/json` and no redirect:

- `apple-app-site-association` lists the app ID (`mobile.ios.team` and `mobile.bundleId`, as `ABCDE12345.com.example.shelf`) for every path, and under `webcredentials`, which lets the app use the domain's passkeys. It is served only when `mobile.ios.team` is set.
- `assetlinks.json` lists the Android application ID with `mobile.android.certFingerprints`, the SHA-256 fingerprints of the certificates that sign the app, with the relations `handle_all_urls` (links) and `get_login_creds` (passkeys). With Play App Signing that is Play's app signing key (Play Console shows it) and, for builds you install yourself, your upload key. It is served only when the fingerprints are set.

The same association lets the app make and use the domain's passkeys: see [Passkeys](device-apis.md#passkeys).

If another server answers for the domain (a CDN or a separate marketing site), serve the two files from there with the same content; `curl https://<domain>/.well-known/assetlinks.json` on a running Tern server shows it.

### Handling a link in script

`onOpenURL` from `@ternkit/tern/native` hears a link before the router does. Return `true` to handle it yourself, and the router doesn't navigate:

```ts
import { onOpenURL } from '@ternkit/tern/native';

onOpenURL(({ url, path }) => {
	if (path.startsWith('/invite/')) {
		acceptInvite(path.slice('/invite/'.length));
		return true;
	}
});
```

A link that came before any listener was registered (the one that launched the app) is delivered to the first listener too.

### Invite links and QR codes

An invite or sign-in link that another device scans needs no typing of server addresses, and the same link works in a browser, in the app, and as a QR code. The pattern, with a chat app at `chat.example.com`:

1. **The server makes the link.** A route creates an invite and returns its URL, such as `https://chat.example.com/join/3f6c1b0e` or `https://chat.example.com/?server=matrix.example.org`. Use the app's own `https` domain, listed in `mobile.links`, rather than its scheme: a phone without the app opens it in the browser, and the server can answer there.
2. **A page shows it.** `<QRCode value={data.invite} label="QR code for joining Acme" />` from [Tern UI](../ui.md#qr-codes) draws it in the page, in a browser and in the app, with no server round trip. Show the link as text too, with a `CopyButton`, for the device that can't scan.
3. **Another device reads it.**
   - Its camera app scans the code and opens the link: with the app installed and the domain associated (universal links on iOS, App Links on Android), it opens the app; otherwise the browser.
   - Or the app scans it itself, with Tern UI's `QRScanner` or [`scanQR()`](device-apis.md#scanning-qr-codes), and gets the text. Check that it is your own link before following it.
   - Or the user pastes it: `QRScanner` has a field for that, which is all there is on Android and in browsers without `BarcodeDetector`.
4. **The app opens it.** A link that opens the app goes to its route with the path, query and fragment intact: `https://chat.example.com/?server=matrix.example.org` opens `/?server=matrix.example.org`, and the page reads `page.url.searchParams.get('server')`, as its `load` functions read the query in Go. To handle it in script instead, `onOpenURL` gets `url` (the whole link) and `path` (`/?server=matrix.example.org`).

```svelte
<!-- src/routes/invite/+page.svelte: shows an invite -->
<script lang="ts">
	import { CopyButton, QRCode } from '@ternkit/tern/ui';
	let { data } = $props(); // data.link from the page's load
</script>

<QRCode value={data.link} label="QR code for joining {data.team}" />
<p>{data.link} <CopyButton text={data.link} /></p>
```

```svelte
<!-- src/routes/join/+page.svelte: on the other device -->
<script lang="ts">
	import { goto } from '@ternkit/tern';
	import { QRScanner } from '@ternkit/tern/ui';

	function scanned(text: string) {
		const url = URL.canParse(text) ? new URL(text) : null;
		if (url?.origin !== 'https://chat.example.com') return; // not an invite
		goto(url.pathname + url.search);
	}
</script>

<QRScanner onscan={scanned} />
```

```ts
// Or in script, for every link that opens the app:
import { onOpenURL } from '@ternkit/tern/native';

onOpenURL(({ path }) => {
	const url = new URL(path, 'https://chat.example.com');
	const server = url.searchParams.get('server');
	if (url.pathname === '/' && server) {
		connect(server);
		return true;
	}
});
```

The query reaches the page in every case: the iOS host passes the whole universal link (`webpageURL`) or scheme link, the Android host the intent's whole URI, and Go keeps the query and fragment when it turns the link into a route path. The `apple-app-site-association` that a Tern server serves matches every path with any query (`components: [{"/": "*"}]`), and the App Links intent filter has no path or query rule, so `/?server=…` and `/join/<token>` both open the app. A tab whose path is `/` takes `/?server=…` as its own page and loads it again with the query.

A link carries what anyone may read: put a single-use token in it rather than a secret that lasts, and let the server check and expire it.

### In development

`tern native dev` registers the app's schemes on the dev host, so `xcrun simctl openurl booted shelf://books/3` or `adb shell am start -a android.intent.action.VIEW -d shelf://books/3` opens the route. Universal links and App Links need a release build with the entitlement and a domain that serves the files above.

## Limits

- The router has no fragment navigation: `#id` links don't scroll to their element. Script can do it with `scrollIntoView()`.
- Screens are pushed and popped with the platform's standard animation; there are no custom transitions. A presented page (see [Sheets and full-screen pages](#sheets-and-full-screen-pages)) isn't restored by a reload in `tern native dev`: the app's stacks are. In a right-to-left app (see [Right to left](styling.md#right-to-left)) the bars are mirrored and screens come in from the left.
- Universal links and App Links cover every path of the domain: a link to an endpoint, a download or a sign-in callback opens the app too when it is installed. There is no list of paths to leave to the browser yet.
- A deep link picks its tab by its path only; it can't replace a whole stack with several screens. A tapped notification opens its page as `goto()` does: see [Notifications and push](notifications.md).
