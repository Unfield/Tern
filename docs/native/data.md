# Data, forms and sign-in

A native screen gets its data and posts its forms the way client-side navigation does on the web: from the same Tern server, through the same endpoints, with the same `load` functions and actions in Go. This page covers page data and the page cache that keeps it for when the server can't be reached, actions and `use:enhance`, cookies and sign-in, and the web APIs the app's JavaScript has for its own requests and timers.

## Page data

A screen loads its page's data with `GET <path>/__data.json<query>` and `Accept: application/json`, the request the web client sends for client-side navigation. The page and its layouts get `data` exactly as on the web. A page that needs no server (no `Load`, actions, layout load or restricting Access rule) makes no request: it renders on the device with empty `data` (see [Pages without a server](navigation.md#pages-without-a-server)).

| The server answers | Native |
|---|---|
| Data | The page renders with it. |
| A redirect (`kit.Redirect` in `load`) | The router follows it; the target takes the place of the page it came from. Up to 20 redirects; a redirect to another site opens the system browser. |
| An error (`kit.NotFound()`, `kit.Error(…)`, a failed `load`) | The app's `+error.svelte` for that route, or Tern's default error page, with the status and message. |
| Streamed data (`kit.Deferred` values in `Data`) | The page renders as soon as its data is in, and each promise resolves when its value arrives, as on the web. |
| Something that isn't JSON (a proxy's error page) | The error page, with the response's status. |
| Nothing: the server can't be reached | The data the page had last, from the [page cache](#when-the-server-cant-be-reached), marked as stale. Without a copy, the error page with status 503 and "Can't reach the server: …". |

A page that the route tree has but that has no `+page.svelte` (an endpoint) shows a 404 "Not a page".

`invalidateAll()` (and `invalidate(key)`, which natively reloads every load of the page) runs the page on top's loads again. Screens lower in the stack are marked stale and load again when they are shown, so a list that a detail page changed is fresh when the user goes back.

## When the server can't be reached

The app keeps the last data of every page it showed, and shows it when the server can't be reached, so an app opens with its last data on a train or in a basement instead of an error page. This includes the first screen when the app starts without a network.

- **What counts as unreachable.** The connection fails (no network, the server is down, DNS), or a proxy in front of it answers `502`, `503` or `504` with something that isn't page data. When the phone says it has no network (`navigator.onLine` is false), the app doesn't wait for a connection that can't succeed and shows the copy at once.
- **Stale data is marked.** `page.stale` is `true` and `page.cachedAt` is when the data was fetched; on the web they are always `false` and `null`. A banner at the top of the screen says "Offline. Showing data from 10:42." `"offlineBanner": false` in tern.json's `mobile` section leaves it out, for an app that shows its own:

  ```svelte
  <script lang="ts">
  	import { page } from '@ternkit/tern';
  </script>

  {#if page.stale}
  	<p class="offline">Offline · last updated {page.cachedAt?.toLocaleTimeString()}</p>
  {/if}
  ```

- **It loads again** when the phone is back online (the `online` event), every 30 seconds while the screen on top shows stale data, when a stale screen is shown again (back, or its tab), and on the next navigation. A screen whose data came from the cache never shows it after fresh data has arrived.
- **Streamed values** are kept with the page: from the cache, they resolve at once with the values they had.
- **Form actions** always go to the server. A post while it can't be reached gets an `error` result (status 500, with the connection's error as its message), which shows the error page unless a `use:enhance` callback handles it. There is no queue of posts to send later.

### What is kept, and for whom

The cache keeps the last successful (`200`) `__data.json` response of each URL, the query included, in the app's cache directory (`Caches` on iOS, the cache directory on Android), up to 20 MB in all and 4 MB per page; the pages used least recently go first. The system may empty that directory when the phone is short of space; the app then starts as without a cache.

It belongs to one user at a time. It is tied to the cookies the app sends to its server, and is emptied as soon as they change: when a user signs in or out, when the server ends a session, when "Keep me signed in" wasn't checked and the app starts again without the session. One user's data is never shown to the next, and nothing of a user's is left after signing out.

Kit sends `Cache-Control: private, no-store` on all page data by default, for browsers and shared caches. The app's cache doesn't follow that default, or there would be nothing to show; it follows a route that asks itself:

```go
// The route's data is never kept on the phone.
const CacheControl = "private, no-store"
```

or, for some requests only, in a load:

```go
ctx.SetHeader("Cache-Control", "no-store")
```

Either way kit adds `Tern-Native-Cache: no-store` to the data response, and the app neither keeps it nor shows an older copy. Use it for pages whose data shouldn't be on the phone's disk, such as a recovery code or an account's secrets. `const CacheControl` also sets the header of the route's HTML page (see [Caching](../caching.md#cache-headers)).

## Form actions

A `<form method="post">` posts to its action in the background with `x-tern-action: true` and `Accept: application/json`, as `use:enhance` does on the web, and the page gets `form` from the result. A form without `use:enhance` behaves as if it had it: a native app has no full page load to fall back to.

What submits a form:

- a tap on a submit button (`<button>` without a type or with `type="submit"`, `<input type="submit">`), whose `name`, `value`, `formaction`, `formmethod` and `formenctype` count as in a browser;
- the return key in a single-line field of the form, which submits with the form's first enabled submit button;
- `form.requestSubmit()`.

The `submit` event fires first; `preventDefault()` in a handler stops the post.

The result is applied as `use:enhance` applies it on the web:

| Result | Native |
|---|---|
| Success | The form is reset, the page's loads run again, and `form` is the action's result (when the action is on the page's own path). |
| Failure (`kit.Fail`, a `kit.FormAction`'s validation) | `form` is the failure's data, and `page.status` its status. The form keeps its values. |
| Redirect | The router navigates there with `invalidateAll`: back to a lower screen if it is in the stack, else in place of the screen that posted; to a tab's page shows that tab (see [Tabs](navigation.md#tabs)). Every other screen is marked stale. |
| Error | The page's error page. |

`use:enhance` with a callback works as on the web: the callback gets `action`, `formData`, `formElement`, `controller`, `submitter` and `cancel`, and the function it returns gets `result` and `update({ reset, invalidateAll })`; `applyAction` is the one from `@ternkit/tern`.

A `GET` form (or a form without `method`) navigates with its fields as the query. A `GET` form whose action is the page's own path renders in place, without a new screen, keeping the focus: a search box or a filter. Files are posted as `multipart/form-data` when the form has `enctype="multipart/form-data"` (Go streams them from disk; see [Device APIs](device-apis.md)); otherwise a file field sends the file's name, as browsers do.

## A complete example

A page with a list loaded in Go and a form whose action validates and saves, then redirects.

`src/routes/todos/page.server.go`:

```go
package todos

import (
	"net/http"
	"strings"
	"sync"

	"github.com/Unfield/Tern/kit"
)

var Access = kit.Public

var (
	mu    sync.Mutex
	items = []string{"Buy milk"}
)

type Data struct {
	Items []string `json:"items"`
}

func Load(ctx *kit.Ctx) (Data, error) {
	mu.Lock()
	defer mu.Unlock()
	return Data{Items: append([]string(nil), items...)}, nil
}

// NewTodo is the form; its tags are the rules, checked on the server.
type NewTodo struct {
	Title string `form:"title" validate:"required,max=80" label:"Title"`
}

var Actions = kit.Actions{
	"add": kit.FormAction(func(ctx *kit.Ctx, in NewTodo) (struct{}, error) {
		title := strings.TrimSpace(in.Title)
		if title == "" {
			return struct{}{}, kit.FieldError("title", "Give the todo a title.")
		}
		mu.Lock()
		items = append([]string{title}, items...)
		mu.Unlock()
		return struct{}{}, kit.Redirect(http.StatusSeeOther, "/todos")
	}),
}
```

`src/routes/todos/+page.svelte`:

```svelte
<script lang="ts">
	import { enhance } from '@ternkit/tern';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	let saving = $state(false);
</script>

<svelte:head>
	<title>Todos</title>
</svelte:head>

<h1>Todos</h1>

<form
	method="POST"
	action="?/add"
	use:enhance={() => {
		saving = true;
		return async ({ update }) => {
			await update();
			saving = false;
		};
	}}
>
	<input name="title" placeholder="What needs doing?" value={form?.values?.title ?? ''} />
	<button type="submit" disabled={saving}>Add</button>
	{#if form?.errors?.title}<p class="error">{form.errors.title}</p>{/if}
</form>

<ul>
	{#each data.items as item (item)}
		<li>{item}</li>
	{/each}
</ul>
```

The same files serve the web and the app. In the app, the return key in the field or a tap on "Add" posts the form; an empty title comes back as a failure with `form.errors.title`, and a saved todo redirects to `/todos`, which renders in place with the new list.

## Sign-in, cookies and CSRF

The app talks to the server with Go's `net/http` and a cookie jar, so session cookies work as in a browser: [Tern accounts](../accounts.md)' sign-in and sign-out work unchanged (Shelf's do).

- **Session cookies**, without an expiry, last until the app's process ends.
- **Persistent cookies** ("Keep me signed in", which sets `Max-Age`) are kept in `cookies.json` in the app's data directory (Application Support on iOS), which only the app can read, and read again at the next start. A broken file starts the app signed out. A cookie the server clears is removed from the file.
- In the Android emulator, cookies for the Mac's `127.0.0.1` and for `10.0.2.2` are the same cookies.

To sign in with another service (OAuth, OpenID Connect), use [`openAuthSession`](device-apis.md#signing-in-with-a-browser): the sign-in page runs in the system's browser, not in the app, and the app gets the callback URL.

Tern's CSRF protection (Go's `http.CrossOriginProtection`) rejects cross-origin browser requests: those with a `Sec-Fetch-Site` of `cross-site`, or an `Origin` that isn't the server's. The native app sends neither header, like `curl` or any other non-browser client, so its posts pass without any change on the server and without an allowance for native apps. Nothing about the web's defaults changes, and a server with `WithTrustedOrigins` or origin checks of its own needs nothing extra for the app.

## fetch

The app's JavaScript has `fetch`, with `Headers`, `Request`, `Response`, `FormData` and `URLSearchParams` bodies, and `AbortController`. Requests run on Go's `net/http` in the background, with the same cookie jar as the page requests.

```svelte
<script lang="ts">
	let stars = $state<number | null>(null);
	let error = $state('');

	async function load(signal: AbortSignal) {
		try {
			const res = await fetch('/api/stats', { signal, headers: { accept: 'application/json' } });
			if (!res.ok) throw new Error(`HTTP ${res.status}`);
			stars = (await res.json()).stars;
		} catch (e) {
			if ((e as Error).name !== 'AbortError') error = (e as Error).message;
		}
	}

	$effect(() => {
		const c = new AbortController();
		load(c.signal);
		return () => c.abort();
	});
</script>

{#if error}<p>{error}</p>{:else if stars !== null}<p>{stars} stars</p>{/if}
```

- **URLs.** A relative URL resolves against the page the app shows, on the app's server (`mobile.server`; see [App config](app-config.md#the-apps-server)). An app without a server can only fetch absolute URLs; its pages' URLs are on `http://localhost`. Requests go to `http` and `https` URLs.
- **Object URLs and `data:` URLs.** `fetch` reads a `data:` URL itself, base64 or percent-encoded, with its media type as the response's `Content-Type` (`text/plain;charset=US-ASCII` when it names none). In Tern Native `URL.createObjectURL` makes a `data:` URL for a `Blob` in memory and a `file:` URL for a file the user picked, so `fetch(URL.createObjectURL(blob))` gives the blob's bytes back, as a browser's `blob:` URL does, through `blob()`, `arrayBuffer()`, `bytes()` and `text()`; a picked file's `file:` URL is read through Go, and no other `file:` path is. Only `GET` and `HEAD` work on them. A `blob:` URL, which only a browser makes, rejects with a `TypeError`, as a revoked one does in a browser. In a browser, Tern's default Content-Security-Policy (`connect-src 'self'`) blocks `fetch` of `blob:` and `data:` URLs; an app that reads them back allows them with `kit.WithCSPSources("connect-src", "blob:", "data:")` (see [Security](../security.md)).
- **Bodies.** A string (sent as `text/plain` unless you set a type), `URLSearchParams` and `FormData` without files (`application/x-www-form-urlencoded`), `FormData` with files (`multipart/form-data`, picked files streamed from disk), a `Blob` or `File`, an `ArrayBuffer` or a typed array.
- **Redirects.** `redirect: "follow"` (the default) follows them; `"manual"` returns the redirect response itself; `"error"` rejects with a `TypeError`.
- **Errors.** A connection error rejects with `TypeError: fetch failed: …`. `abort()` rejects with an `AbortError`; the request itself still finishes in the background, and its answer is dropped.
- **Responses** are read whole, up to 32 MB (more is cut off). A body that is UTF-8 text comes as text, any other (an image, an encrypted file) as bytes, unchanged: `text()` and `json()` decode UTF-8, `arrayBuffer()`, `bytes()` and `blob()` give the bytes as they came. A body is read once, as in browsers; `clone()` it first to read it twice. `body` is `null` (no streams), `redirected` is always `false`, and `url` is the final URL after redirects.
- The `credentials`, `cache`, `mode` and `keepalive` options are accepted and have no effect: every request uses the app's cookie jar.

## Timers

`setTimeout`, `setInterval`, `setImmediate`, `queueMicrotask`, `requestAnimationFrame` and their `clear` and `cancel` functions work as on the web. They run on Go's timers: when one is due, the host calls into the app on the main thread, which runs it and updates the views.

- `requestAnimationFrame` calls back about every 16 ms with `Date.now()` as its argument, not a high-resolution frame time.
- An interval keeps its period even if its callback throws.
- On iOS, due work runs when the main run loop is about to sleep, after the frame of the event that queued it was committed: a `setTimeout(fn, 0)` in a tap's handler never delays that tap's frame. On Android it runs as messages on the main looper, after the frame.

## location and document

`location` is the URL of the page the app shows: `href`, `origin`, `pathname`, `search` and the rest work. Setting `location.href` or calling `location.assign` navigates with `goto`, `location.replace` with `replaceState`, and `location.reload()` runs `invalidateAll()`. In an app of one component without a router, `location.href` is the app's server.

`document` is a small object for code that expects one: `getElementById`, `activeElement` (the focused element, else `document.body`), `documentElement` (whose attributes, such as `data-theme` and `lang`, apply to every screen), `body` and `head` (detached nodes for code that appends to them), `createElement`, `createTextNode`, and `addEventListener` for events that bubble from any screen. `document.querySelector` returns `null`: each screen is its own tree, so query from an element (`bind:this`) instead.

## The host function

`fetch`, timers and the [device APIs](device-apis.md) are backed by one function, `__tern_host`, which package `mobile` binds in both engines: QuickJS's host functions in the dev host, and the compiled bundle's realm in a release build. Requests and timers run on Go's goroutines and timers; when one finishes, Go wakes the host from another thread, and the host calls `Tick` on the main thread, which delivers the results to the app and returns view patches. The same path runs in development and in a release build, so the two behave the same (`examples/native-todo/core` checks that a fetch and a timer make the same patches in both engines). See [How it works](how-it-works.md) for the rest of the picture.
