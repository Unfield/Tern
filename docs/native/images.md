# Images

An `<img>` in a Tern Native app is a native image view (`UIImageView` on iOS, `ImageView` on Android). The host loads and decodes the image in the background; Go lays the page out without waiting for it.

## Sizes

The layout doesn't wait for images. Until an image loads, its size is what its `width` and `height` attributes (CSS pixels, which are points on iOS and dp on Android) or its CSS say; an image with neither is 0 × 0. Once the host has loaded it, it reports the picture's natural size (its pixels), and an image without a CSS size is laid out again as in a browser:

- With no CSS width or height, it takes its `width` and `height` attributes, or the picture's size, scaled down by `max-width`.
- With only a CSS width, such as `width: 100%`, its height follows the picture's ratio. A height in percent of a parent whose height is auto, such as `height: 100%` in a flex `<figure>`, counts as auto, so the image is as tall as the picture at its width.
- With both `width` and `height` attributes, their ratio applies until the picture loads, then the picture's own, as browsers map the attributes to `aspect-ratio: auto w / h`.

`object-fit` works with all of these. The element gets `load` with `naturalWidth` and `naturalHeight` set, also when the picture came from the cache.

Give images a size anyway where you can: the page doesn't move when they arrive.

```svelte
<img src="/avatars/{user.id}.jpg" alt={user.name} width="48" height="48" class="avatar" />

<img src={post.cover} alt="" class="cover" />

<style>
	.avatar {
		border-radius: 50%;
		object-fit: cover;
	}
	.cover {
		width: 100%;
		height: 200px;
		object-fit: cover;
	}
</style>
```

The same markup works in a browser, where the sizes also prevent layout shifts.

## Where images load from

| `src` | Natively |
|---|---|
| `https://…`, `http://…` | Loaded by the host's HTTP client in the background |
| `/path` or another relative URL | Resolved against the app's server (`mobile.server`, or `tern native dev`'s server), not against the page's path: write root-relative paths such as `/images/logo.png` |
| `data:…` | Decoded in the background, base64 or percent-encoded |
| `URL.createObjectURL(file)` for a picked file | A `file://` URL the host decodes at about the screen's size (see [Picked photos](#picked-photos)) |
| `URL.createObjectURL(blob)` for a `Blob` in memory, such as `new Blob([bytes], { type: 'image/png' })` or `await res.blob()` | A `data:` URL of its bytes, in base64 |

`src` can be set as an attribute (`<img src={url}>`) or as a property (`img.src = url`). Reading `img.src` returns the attribute as written, not resolved against the server.

`srcset`, `sizes`, `<picture>`'s `<source>` elements, `loading` and `decoding` are ignored: the host loads `src`. An image's view is made only when its row comes near the visible area (see [Long lists](lists.md)), so images far down a list load when the user scrolls to them, as `loading="lazy"` does in a browser.

Image requests come from the host, not from Go's HTTP client that `fetch`, page data and form actions use, but they carry the same session: for each request the host asks Go for the cookies its jar holds for that URL, so an image behind the app's sign-in loads. Only images on the app's own server (the same scheme, host and port as `mobile.server`, or the dev server) get cookies; an image on any other host is requested without them. A redirect is followed one hop at a time, and each hop gets cookies only if it is on the app's server too, so a redirect to a CDN doesn't take the session along. The image cache is keyed by URL, not by cookie: an image whose content depends on who is signed in should have a URL that does too.

Use HTTPS for images. A release build allows plain HTTP only when `mobile.server` is itself `http://`, and then on iOS only to the local network (App Transport Security's `NSAllowsLocalNetworking`); on Android it allows cleartext traffic. The dev host allows plain HTTP everywhere, so an `http://` image that shows in development can fail in a release build.

## Caching

| | iOS | Android |
|---|---|---|
| Download | `URLSession`, with a URL cache of 8 MB in memory and 100 MB on disk, following the server's cache headers | `HttpURLConnection` with an `HttpResponseCache` of 100 MB on disk, in the app's cache directory |
| Decoded images | An `NSCache` of up to 64 MB, which iOS empties under memory pressure | An `LruCache` of an eighth of the app's heap |

The same URL shown twice is loaded once: requests for a URL that is already loading wait for it. Give images cache headers (`Cache-Control: max-age=…`) on the server to keep them on disk between launches.

## object-fit and alt

`object-fit` takes `fill` (the default), `contain`, `cover`, `none` and `scale-down`. `object-position` is not supported: the image is centered.

`alt` is the image's accessible name, which VoiceOver and TalkBack read. An image with `alt=""` (and no `aria-label`) is decorative and not read. See [Accessibility](accessibility.md).

Padding and borders on an `<img>` work: the image is drawn inside them. `border-radius` rounds it.

## Tappable images

An image with an `onclick` handler, or inside a link or a button, is a tap target:

```svelte
<a href="/photos/{photo.id}">
	<img src={photo.thumb} alt={photo.title} width="96" height="96" />
</a>
```

## Picked photos

A photo from `<input type="file" accept="image/*">` (see [Device APIs](device-apis.md)) is shown with `URL.createObjectURL(file)`. Its URL is a `file://` URL in the app's cache, and the host decodes the photo at about the screen's size, so a 48-megapixel photo doesn't take 200 MB. On Android the camera's EXIF orientation is applied.

```svelte
<script>
	let preview = $state('');
	function picked(e) {
		const file = e.currentTarget.files[0];
		if (file) preview = URL.createObjectURL(file);
	}
</script>

<input type="file" accept="image/*" onchange={picked} />
{#if preview}<img src={preview} alt="The chosen photo" width="300" height="300" style="object-fit: contain" />{/if}
```

## Images in the bundle

The native build bundles the app with Vite's library mode, which inlines an image a component imports (`import logo from './logo.png'`) as a `data:` URL. That suits small images such as logos; serve large ones from the server instead.

The `Image` component of `@ternkit/tern` renders an `<img>` with `width` and `height`, so it shows natively, loading its `src` (its `srcset` and `<source>` elements are ignored). Give it a URL, which the server's images plugin resizes, as on the web. `?image` imports (`import hero from './hero.jpg?image'`) are made by Tern's Vite plugin, which the native build doesn't run: they don't work natively yet.

## SVG

An inline `<svg>` is drawn as native shapes, not as an image: see [Styling and layout](styling.md#inline-svg). An `<img src="icon.svg">` doesn't decode on either platform; inline the SVG instead.

## Not supported

- Natural sizes: an image without a size is 0 × 0.
- `srcset`, `sizes` and `<picture>` sources: `src` is loaded.
- SVG files in `<img>`, and animated GIFs (the first frame shows).
- `object-position` and `background-image`.
