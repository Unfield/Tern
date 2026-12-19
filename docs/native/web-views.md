# Web views

An `<iframe>` in a Tern Native app is a native web view: `WKWebView` on iOS, `android.webkit.WebView` on Android. Go lays it out like any other box, and the page inside it is an ordinary web page with its own engine, storage and scripts. Use it for what has to be a web page, such as an embedded widget, a payment form or a call page; the app around it stays native. In the browser build the same element is a real `<iframe>`.

```svelte
<script>
	let frame = $state();
	let replies = $state([]);

	$effect(() => {
		const listen = (e) => {
			if (e.source !== frame?.contentWindow || e.origin !== 'https://widget.example') return;
			replies = [...replies, e.data];
		};
		window.addEventListener('message', listen);
		return () => window.removeEventListener('message', listen);
	});

	function hello() {
		frame.contentWindow.postMessage({ type: 'hello' }, 'https://widget.example');
	}
</script>

<iframe bind:this={frame} src="https://widget.example/embed" title="Widget" allow="camera; microphone; autoplay"
	onload={() => console.log('loaded')}></iframe>
<button onclick={hello}>Say hello</button>
```

`examples/native-modules` has a web view whose `srcdoc` page echoes messages, and host tests that check both directions.

## Size

As in a browser: 300 by 150 points unless CSS, or the `width` and `height` attributes, say otherwise, with a 2px inset border that CSS can replace. `width: 100%` and a fixed height, or `aspect-ratio`, are the usual ways to size one. The page inside scrolls itself.

## Attributes

| Attribute | Natively |
|---|---|
| `src` | The page's URL, resolved against the app's (its server, or `http://localhost/` without one). Links and redirects inside the page stay in the web view. |
| `srcdoc` | An HTML document to show instead of `src`. Its base URL is the app's, so its origin is the app's, as in a browser. |
| `title` | The web view's name for VoiceOver and TalkBack, which read the page inside it. |
| `allow` | `camera`, `microphone`, `autoplay` and `fullscreen` (also `allowfullscreen`). See [Camera, microphone and media](#camera-microphone-and-media). `display-capture` isn't granted by either platform's web view. Other features are ignored. |
| `sandbox` | Without `allow-scripts`, the page runs no JavaScript (and gets no messages). Without `allow-popups`, `target=_blank` and `window.open` do nothing. Without `allow-same-origin`, a `srcdoc` page has no base URL and its origin is `null`. The other tokens (forms, modals, top navigation, downloads) aren't enforced: the page can't navigate the app, which has no top-level browsing context to take, but it can submit forms and show `alert()`. |
| `loading="lazy"` | The page loads once the web view comes near the screen. Go already makes views only for what is near the visible part of a long page. |
| `referrerpolicy` | Applied to the first request of `src`, which carries the `Referer` the policy gives for the app's URL (`strict-origin-when-cross-origin` by default, as in a browser). Requests the page itself makes follow the platform's rules. |
| `name`, `csp`, `credentialless` | Ignored. |

The element gets `load` each time its page has loaded. `iframe.contentDocument` is `null`, as for a page of another origin: the app talks to the page with messages only.

## Messages

`iframe.contentWindow.postMessage(data, targetOrigin)` delivers a `message` event to the page if the page's origin is `targetOrigin` (`"*"` for any, `"/"` for the app's own), as a browser does. The page's `window.parent.postMessage(data, targetOrigin)` (or `window.top`) arrives as a `message` event on the app's `window`, with `event.source === iframe.contentWindow` and `event.origin` the page's origin, if `targetOrigin` is `"*"` or the app's origin; otherwise it is dropped, as in a browser. Messages from frames inside the page go to that page, not to the app.

Data crosses as JSON: objects, arrays, strings, numbers, booleans and `null` arrive as such; `undefined` properties are dropped, `Date`s become strings, and functions, symbols and `BigInt`s throw a `DataCloneError`, as structured clone does. `Map`, `Set`, typed arrays and `MessagePort`s (the `transfer` list) aren't supported. A bad target origin throws a `SyntaxError`.

A message the app sends before the page has loaded waits for it. Under the hood the host adds a small script to every page of the web view, which replaces `window.parent` and `window.top`; a page that compares `window.parent === window` to find out whether it is framed sees that it is.

## Navigation and new windows

A link or redirect inside the page loads in the web view. `target=_blank` links and `window.open` open the URL in the system browser, unless the `sandbox` forbids popups. Links to other schemes (`mailto:`, `tel:`, an app's scheme) open what the system has for them. The web view has no back button of its own.

## Camera, microphone and media

Media plays inline, not in the system's full-screen player. Without `allow="autoplay"`, audio and video start only after a tap; with it, they start by themselves, as a call page needs.

A page's `getUserMedia` gets the camera or the microphone only when both hold:

- the iframe's `allow` names it (`allow="camera; microphone"`), and
- the app declares the permission in [`mobile.permissions`](app-config.md#permissions): `camera` (on by default on iOS; Android's `CAMERA` only when `mobile.permissions` names `camera`) and `microphone` (opt-in: `"microphone": "Lets you talk in calls."`).

The system then asks the user as it does for the app; a "no" is the page's `NotAllowedError`. `allow="fullscreen"` lets the page's video and `requestFullscreen` go full screen (iOS 15.4 and later for elements other than video).

## Debugging

In every build but a store build, the web views are inspectable: Safari's Web Inspector (Develop menu, the Simulator or the phone) on iOS 16.4 and later, `chrome://inspect` on Android.

## Limits

- The web view's page has its own cookies and storage, separate from the app's (`fetch` in the app uses Go's cookie jar). Signing the page in is the page's job, or the app passes a token in the URL or a message.
- On Android, the script that provides `window.parent` runs when a page starts and when it finishes loading (a `srcdoc` page has it before its first script). A page from `src` that posts in its first inline script, before the page started, loses that message; post after `DOMContentLoaded` or `load`, or answer a message from the app.
- `display-capture` (screen sharing), Payment Request and WebAuthn in the page are what the platform's web view supports, which is little; Bluetooth, USB and serial aren't available.
- The page's `window.parent` is a stand-in with `postMessage` only.
- In `tern native dev` the web view loads its pages from the network as in a release build; the dev host doesn't reload it when the app's code changes.
