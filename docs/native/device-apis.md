# Device APIs

A Tern Native app reaches the device through the web's own APIs: `navigator.geolocation`, `navigator.clipboard`, `navigator.share`, `<input type="file">`, `localStorage` and the rest. The hosts implement them with each platform's system APIs, so the same component runs unchanged in a browser.

The APIs follow the specifications' shapes: promises where the web has them, `GeolocationPositionError` with its codes, and `DOMException`-style errors such as `NotAllowedError` and `AbortError`. What the web has no API for (haptics, notifications scheduled for later, biometrics, signing in with a browser, secure storage, crash reports, scanning QR codes, your own native code) is in `@ternkit/tern/device`: see [Gestures and haptics](gestures.md#haptics), [Notifications and push](notifications.md), [Biometrics](#biometrics), [Signing in with a browser](#signing-in-with-a-browser), [Scanning QR codes](#scanning-qr-codes), [Crash reports](#crash-reports) and [Native modules](modules.md). The design is recorded in [ADR 0035](../adr/0035-native-gestures-and-device-apis.md).

## An example

This component uses most of the APIs on this page. It runs in a browser and in the app:

```svelte
<script>
  let where = $state('');
  let photo = $state(null);
  let count = $state(Number(localStorage.getItem('count') ?? 0));
  let online = $state(navigator.onLine);

  $effect(() => {
    const on = () => (online = true);
    const off = () => (online = false);
    window.addEventListener('online', on);
    window.addEventListener('offline', off);
    return () => {
      window.removeEventListener('online', on);
      window.removeEventListener('offline', off);
    };
  });

  function locate() {
    navigator.geolocation.getCurrentPosition(
      (p) => (where = `${p.coords.latitude.toFixed(5)}, ${p.coords.longitude.toFixed(5)}`),
      (e) => (where = e.code === e.PERMISSION_DENIED ? 'No access' : e.message),
      { enableHighAccuracy: true, timeout: 15000 },
    );
  }

  async function share() {
    try {
      await navigator.share({ title: 'Tern', url: 'https://tern.land' });
    } catch (e) {
      if (e.name !== 'AbortError') throw e; // AbortError: the sheet was dismissed
    }
  }

  function picked(e) {
    const file = e.currentTarget.files[0];
    if (file) photo = URL.createObjectURL(file);
  }

  async function upload(e) {
    const file = e.currentTarget.files[0];
    if (!file) return;
    const body = new FormData();
    body.append('photo', file);
    await fetch('/upload', { method: 'POST', body });
  }

  function bump() {
    count += 1;
    localStorage.setItem('count', String(count));
  }
</script>

<p>{online ? 'Online' : 'Offline'} · {navigator.language}</p>

<button onclick={locate}>Where am I?</button> {where}
<button onclick={() => navigator.clipboard.writeText(where)} disabled={!where}>Copy</button>
<button onclick={share}>Share</button>

<label>Choose a photo <input type="file" accept="image/*" onchange={picked} /></label>
<label>Take a photo <input type="file" accept="image/*" capture="environment" onchange={picked} /></label>
{#if photo}<img src={photo} alt="" width="240" height="180" style="object-fit: cover" />{/if}

<label>Upload a photo <input type="file" accept="image/*" onchange={upload} /></label>

<button onclick={bump}>Pressed {count} times</button>
```

The relative `/upload` URL resolves against the app's server (`mobile.server`, see [Data, forms and sign-in](data.md)). `examples/native-todo`'s "Gerät" tab has a card for each API.

## What maps to what

| API | iOS | Android |
|---|---|---|
| `navigator.geolocation`: `getCurrentPosition`, `watchPosition`, `clearWatch`; `enableHighAccuracy`, `timeout`, `maximumAge` | Core Location, When In Use; `kCLLocationAccuracyBest` for high accuracy, else a hundred meters | `LocationManager`, without Play services: every provider that is on (GPS, fused, network); the first fix answers |
| `navigator.clipboard.writeText`, `readText`, `read`, `write` | `UIPasteboard`; reading what another app copied shows a Paste button (`UIPasteControl`) by the element tapped, as Safari does, and a tap elsewhere is `NotAllowedError` | `ClipboardManager`; Android 13 and later show a toast when the app reads what another app copied |
| `navigator.share({ title, text, url, files })`, `navigator.canShare` | `UIActivityViewController`, files as file URLs; dismissed is `AbortError` | The share sheet (an `ACTION_SEND` or `ACTION_SEND_MULTIPLE` chooser), files as `content:` URIs of the host's own provider; without a chosen target, `AbortError` |
| `navigator.credentials.create`, `get` with `publicKey` (passkeys), `PublicKeyCredential` | AuthenticationServices (`ASAuthorizationPlatformPublicKeyCredentialProvider`); cancelled is `NotAllowedError` | Credential Manager (`android.credentials.CredentialManager`) on Android 14 and later; older versions have no `navigator.credentials` |
| `<input type="file">` with `accept`, `multiple`, `capture` | Without `accept`, or with images or videos in it, a menu at the input, as Safari's: Photo Library (`PHPickerViewController`), Take Photo (`UIImagePickerController`, where there is a camera) and Choose File (the document picker). Other types: the document picker. `capture`: the camera | Without `accept`, or with images or videos in it, a menu at the input with the photo picker (`ACTION_PICK_IMAGES`, Android 13 and later), the camera app (`ACTION_IMAGE_CAPTURE`) and the files (`ACTION_OPEN_DOCUMENT`). Other types: `ACTION_GET_CONTENT`. `capture`: the camera app |
| `navigator.setAppBadge`, `clearAppBadge` | The app icon's number (see [The badge](notifications.md#the-badge)) | The number of notifications shown afterwards; launchers show a dot or that number |
| `crypto.getRandomValues`, `crypto.randomUUID` | Go's `crypto/rand` (the system's secure source) | The same |
| `openAuthSession` (`@ternkit/tern/device`) | `ASWebAuthenticationSession` | A Custom Tab of the default browser, or the browser itself |
| `scanQR` (`@ternkit/tern/device`) | AVFoundation's `AVCaptureMetadataOutput` with `.qr`, in a full-screen camera view | Not yet: `NotSupportedError` (Android has no QR reader of its own) |
| `biometrics.availability`, `authenticate` (`@ternkit/tern/device`) | LocalAuthentication: Face ID, Touch ID, Optic ID, and the passcode with `passcode: true` | The framework's `BiometricPrompt`, strong (class 3) biometrics, and the PIN, pattern or password with `passcode: true` |
| `localStorage`, `sessionStorage` | Go: `localStorage.json` in the app's data directory | The same |
| `deviceInfo()` (`@ternkit/tern/device`) | The machine identifier (`utsname`) as a marketing name, `UIDevice`'s system name and version, the bundle's version and build | `Build.MANUFACTURER` and `Build.MODEL`, `Build.VERSION.RELEASE`, the package's version name and code |
| `navigator.onLine`, `online` and `offline` events | `NWPathMonitor` | `ConnectivityManager`'s default network |
| `navigator.language`, `navigator.languages` | `Locale.preferredLanguages` | `LocaleList` |
| `Intl`, `toLocaleString`, `localeCompare`: the default locale and time zone | The region format (`AppleLocale`) and `TimeZone.current` | The format locale (`Locale.Category.FORMAT`) and `TimeZone.getDefault()` |
| `matchMedia(query)` with `matches` and `change` | Go's media queries; `prefers-reduced-motion` from Reduce Motion, `prefers-contrast` from Increase Contrast | `prefers-reduced-motion` when animations are off, `prefers-contrast` from the contrast setting |

## Geolocation

The first request asks for the permission, as a browser does. A refusal fails every waiting request with code 1 (`PERMISSION_DENIED`), and ends a watch. A position has the web's shape: `coords.latitude`, `longitude`, `accuracy`, `altitude`, `altitudeAccuracy`, `heading`, `speed` (the last four `null` when the platform doesn't know them) and `timestamp`.

- `timeout` runs in JavaScript, as the specification has it: when it expires the callback gets code 3 (`TIMEOUT`) and the request is stopped. Without `timeout` a request waits as long as it takes.
- `maximumAge` answers from the last position the app got, or else from the platform's last fix, if it is recent enough.
- A watch reports each fix until `clearWatch`, and stops with the app.

```js
const id = navigator.geolocation.watchPosition(
  (p) => console.log(p.coords.latitude, p.coords.longitude, p.coords.accuracy),
  (e) => console.warn(e.code, e.message),
  { enableHighAccuracy: true },
);
// later
navigator.geolocation.clearWatch(id);
```

The build declares the `location` permission with a default reason; see [Permissions](app-config.md#permissions) to give your own reason or leave it out.

## Clipboard

`writeText` and `readText` handle text, which is what most apps need; `read` and `write` take and give `ClipboardItem`s of `text/plain` (`ClipboardItem.supports('text/plain')`), and `write` with no `text/plain` item rejects with `NotAllowedError`.

On iOS, an app may read what it copied itself at once. What another app copied, iOS lets it read only with the user's consent: rather than the Allow Paste alert, which iOS shows only for some reads and which the Simulator can't show at all (the read fails with `PBErrorDomain` 13), the host shows the system's Paste button (`UIPasteControl`) above the element that was tapped, as Safari does for `readText()`. A tap on it resolves the promise with the text; a tap anywhere else rejects it with `NotAllowedError`. Call `readText` in the tap's handler, so that the button shows next to what was tapped. On Android the read is immediate; Android 13 and later show a toast that the app pasted from the clipboard.

## Sharing

`navigator.share` opens the share sheet with a `title`, `text`, `url` (a relative URL resolves against the app's server) and `files`. It resolves when the user shared and rejects with `AbortError` when they dismissed the sheet. A second call while a share is open rejects with `InvalidStateError`, and a call without any of the four fields throws a `TypeError`.

`files` takes `File` objects: ones the user picked with a file input, and ones the app made (`new File([csv], 'export.csv', { type: 'text/csv' })`). Go copies or writes each into a directory of its own under the app's cache directory (`tern-share`), under the file's name, so the receiving app sees `export.csv` rather than a temporary name; the next launch empties that directory. On Android the host's content provider (`land.tern.host.TernFiles`, at `<application id>.tern.files`) serves only that directory, read only, to the app the user chose.

```js
const file = new File([csv], 'export.csv', { type: 'text/csv' });
if (navigator.canShare({ files: [file] })) await navigator.share({ files: [file], title: 'Export' });
```

`canShare({ files })` is true for up to 64 files of together at most 256 MB; anything that isn't a `File`, or more than that, is false, and `share` rejects with `NotAllowedError`. Unlike browsers, there is no list of allowed file types: the receiving apps decide what they take.

## Passkeys

`navigator.credentials.create()` and `get()` with `publicKey` make and use passkeys, as WebAuthn does in a browser, so `@ternkit/tern`'s `registerPasskey()` and `signInWithPasskey()`, and Tern UI's `Passkeys` and `SignIn` with `passkey`, work in the app with the accounts package's endpoints. The renderer sends the options to the host as JSON (binary fields in base64url, as `PublicKeyCredential.toJSON()` writes them), the platform shows its passkey sheet, and the answer becomes a `PublicKeyCredential` with `ArrayBuffer`s. The relying party is `rp.id` or `rpId`, or else the host of the app's server, as a browser uses the page's.

A passkey belongs to a web domain, and the platform only lets an app use one for a domain that says the app may:

- tern.json's `mobile.links` lists the domain (see [Deep links](navigation.md#deep-links)). The iOS build then has the `webcredentials:` associated domain as well as `applinks:`, and the server's `apple-app-site-association` lists the app under `webcredentials`.
- On Android, the server's `assetlinks.json` gives the app the `delegate_permission/common.get_login_creds` relation as well as `handle_all_urls`, with the SHA-256 fingerprints of the certificates that sign it (`mobile.android.certFingerprints`). Credential Manager then signs with the origin `android:apk-key-hash:` and the certificate's hash, which the accounts package accepts for those certificates (`kit.Ctx.NativeOrigins`); the iOS app signs with the domain's own `https` origin.
- The app talks to that domain: `mobile.server` is `https://` it, since the accounts package takes the relying party from the request's host.

Errors are a browser's: `NotAllowedError` when the user cancels or has no passkey for the site, `InvalidStateError` when one of `excludeCredentials` is already on the phone, `SecurityError` (iOS) or `NotAllowedError` (Android) when the app isn't associated with the domain, and `NotSupportedError` for a `mediation: 'conditional'` request, which isn't supported. `PublicKeyCredential.isUserVerifyingPlatformAuthenticatorAvailable()` is true on iOS and on Android 14 and later. On Android 13 and older, `navigator.credentials` is undefined, so Tern UI hides the passkey buttons and `Passkeys` says the device can't add one; the host doesn't bundle `androidx.credentials`, which would reach back to Android 9 with Play services.

What has been checked: the JSON both ways, the requests the hosts build, and that both hosts compile. Making and using a passkey end to end needs a build signed for an App ID with the Associated Domains capability, a domain that serves the two files over HTTPS, and on Android a release-signed APK whose fingerprint the domain lists; the simulator and the emulator with a development build show the system's refusal instead.

## Files and the camera

A tap on a file input, on its `<label>`, or `input.click()` opens the picker. The chosen files become the input's `files`, then `input` and `change` fire, as in a browser. Canceling fires `cancel`. `bind:files` works.

- **Which picker.** `accept` (MIME types such as `image/png`, wildcards such as `image/*`, extensions such as `.pdf`) chooses it, as in a mobile browser:
  - Without `accept`, or when it names images or videos (`image/*`, `image/png, .pdf`), a menu offers the photo library, the camera and the files: Photo Library, Take Photo (Take Photo or Video when videos are allowed and the app declares the `microphone` permission) and Choose File. On iOS it's a menu at the input (a `UIMenu`, with the symbols `photo.on.rectangle`, `camera` and `folder`), or at the label or button the user tapped when the input has no view of its own (an input with `opacity: 0` over a button, as `Composer`'s paperclip, or a hidden input inside a label); before iOS 17.4 an action sheet. On Android it's a menu at the input with the same icons, which opens the photo picker (Android 13 and later), the camera app or the file picker; without a view to show it from, a sheet from the bottom of the screen. A tap outside the menu closes it, and the input fires `cancel`. The photo library offers what `accept` allows: images, videos or both.
  - When `accept` names only other types (`.pdf`, `text/csv`), the document picker opens (`ACTION_GET_CONTENT` on Android).
  - `capture` (`environment` or `user`) with an `accept` of only images or videos opens the camera directly.
  - The camera is left out where the system reports no camera, on iOS when the `camera` permission is turned off, and on Android when the app declares `CAMERA` and the user hasn't granted it. Without a camera, `capture` shows the menu instead.
  - `multiple` allows more than one file, in the photo library and in the files.
  - The texts are Tern's own `tern.native.file.*` messages: the input's `button` (Choose File) and `count` ("{count} files", shown when the user picked several), and the menu's `library`, `camera`, `cameraVideo`, `files` and `cancel`. In an app with `src/locales` they follow the app's locale, and the app can override them in its messages like any `tern.*` text. Without `src/locales` they follow the [app's language](#the-apps-language) if it set one, else the phone's (English and German ship). The pickers themselves are the system's, in the system's language (see [The app's language](#the-apps-language)).
- **The files.** Each is a `File` with `name`, `type`, `size`, `lastModified`, `arrayBuffer()`, `text()` and `slice()`; `FileReader` works too. On iOS a photo keeps its format if it is JPEG, PNG, GIF or WebP, and anything else (HEIC) is converted to JPEG, as Safari does; a camera photo is JPEG on both platforms.
- **Where they live.** The host copies picked files into the app's cache directory, which is emptied at the next launch. JavaScript reads a file's bytes only when it asks (`arrayBuffer()`, `text()`, `FileReader`), up to 64 MB per file; a larger file fails to read.
- **Showing a photo.** `URL.createObjectURL(file)` returns a `file://` URL that `<img>` decodes at about the screen's size, so a 48-megapixel photo doesn't take hundreds of megabytes. `URL.revokeObjectURL` does nothing.
- **Uploading.** `FormData` with files posts as `multipart/form-data`, through `fetch` or a `<form enctype="multipart/form-data">`. Go streams the file from disk, so an upload doesn't load it into memory.
- Only files the user picked can be read or posted.

A hidden file input (`hidden`) behind a styled button is the usual way to put the picker behind your own design. A file input styled `opacity: 0` over a drop zone (Tern UI's `FileUpload`) stays invisible and opens the picker when the zone is tapped, as in a browser.

The build declares the `camera` permission on iOS (the photo picker itself needs no permission); see [Permissions](app-config.md#permissions).

## Random values

`crypto.getRandomValues(array)` and `crypto.randomUUID()` work as in browsers, synchronously, with bytes from Go's `crypto/rand`, which reads the system's secure random source. They work in a release build and in `tern native dev`, and in a module's top-level code too.

- `getRandomValues` fills an integer typed array (`Int8Array` to `Uint32Array`, `Uint8ClampedArray`) in place and returns the same array. Another kind of array, such as a `Float64Array` or a `DataView`, throws `TypeMismatchError`; more than 65536 bytes throws `QuotaExceededError`.
- `randomUUID` returns a version 4 UUID in lower case, such as `"3b241101-e2bb-4255-8caf-4136c566a962"`.

`crypto.subtle` (hashing, encryption, signatures) isn't there; a [native module](modules.md) in Go can do that work with Go's `crypto` packages.

## Biometrics

`biometrics` in `@ternkit/tern/device` asks the user to confirm it's them with Face ID, Touch ID or Optic ID on iOS, or a fingerprint, face or iris on Android. It is a native module ([`mobile/modules/biometrics`](../../mobile/modules/biometrics)) that every app has.

```svelte
<script>
  import { biometrics } from '@ternkit/tern/device';

  let status = $state(null);
  $effect(() => {
    biometrics.availability().then((s) => (status = s)); // { kind, available, reason, passcode }
  });

  async function unlock() {
    try {
      await biometrics.authenticate({ reason: 'Unlock your notes', passcode: true });
      // recognized
    } catch (e) {
      if (e.name === 'AbortError') return; // the user canceled
      throw e;
    }
  }
</script>

{#if status?.available}
  <button onclick={unlock}>Unlock with {status.kind === 'faceId' ? 'Face ID' : 'biometrics'}</button>
{/if}
```

`availability()` resolves to:

| Field | Values |
|---|---|
| `kind` | `faceId`, `touchId`, `opticId` (iOS); `fingerprint`, `face`, `iris` (Android, the first the phone has in that order); `none` |
| `available` | Whether `authenticate` can ask now |
| `reason` | When not available: `notSupported` (no biometrics), `notEnrolled` (none set up), `lockedOut` (iOS, after too many failed tries), `notAllowed` (`mobile.permissions.biometrics` is `false`, or the user turned the app's Face ID off in Settings) |
| `passcode` | Whether the device has a passcode, PIN, pattern or password |

`authenticate({ reason, passcode, title, cancel })` resolves when the user is recognized. `reason` is required: iOS shows it with Touch ID and the passcode (with Face ID it shows the usage description), Android under the title. `title` is Android's title (default: the app's name), `cancel` the cancel button's label. With `passcode: true` the device passcode can stand in, and the system offers it after failed tries or when biometrics are locked out; without it, the prompt has no passcode button. It rejects with an error whose `name` says why:

| Name | When |
|---|---|
| `AbortError` | The user canceled, or the system did (the app left the screen) |
| `NotEnrolledError` | No face or fingerprint is set up (with `passcode`, no passcode either) |
| `LockedOutError` | Too many failed tries: biometrics are locked until the passcode is entered |
| `AuthenticationError` | The face or finger wasn't recognized, and the prompt gave up (iOS) |
| `NotAllowedError` | The app may not use biometrics (see `reason: notAllowed`) |
| `NotSupportedError` | The device has no biometrics, or the page runs in a browser |
| `OperationError` | Anything else |

On Android a finger that doesn't match leaves the prompt up for another try; five in a row lock biometrics out for 30 seconds (`LockedOutError`). Android accepts only strong (class 3) biometrics, the kind a Keystore key can require, so a phone whose face unlock is weaker reports `notSupported` for it.

### Secrets behind biometrics

[Secure storage](modules.md#secure-storage) can keep an item that only biometrics open: `set(key, value, { biometrics: true })`. Setting doesn't ask; `get(key, { reason })` asks first and rejects as `authenticate` does (`AbortError` when the user cancels). With `{ biometrics: true, passcode: true }` the passcode can open it too.

```js
await secureStorage.set('vault-key', key, { biometrics: true });
const key = await secureStorage.get('vault-key', { reason: 'Open your vault' }); // asks for Face ID
```

| | iOS | Android |
|---|---|---|
| The item | A Keychain item with an access control: `.biometryCurrentSet`, or `.userPresence` with `passcode`; readable only while the device is unlocked, on this device only | The value encrypted with a fresh AES-256-GCM key, which is wrapped with an RSA key pair in the Android Keystore whose private key needs the user's authentication for every use (`setUserAuthenticationParameters(0, …)`); `get` unwraps it in a `BiometricPrompt` `CryptoObject` |
| A face or finger enrolled later | The item can't be read: `get` removes it and returns `null` (not with `passcode`) | The same: the key pair is invalidated (`setInvalidatedByBiometricEnrollment`), and its items are removed |
| No biometrics set up | `set` rejects with `NotEnrolledError` | The same |

An app that keeps a vault key this way should keep a way back in, such as the user's password or a recovery key, for when a new fingerprint or face makes the item unreadable.

### Usage description

Face ID needs a usage description, which iOS shows the first time the app asks. It comes from tern.json's `mobile.permissions.biometrics` (default: "The app uses Face ID to confirm it's you."); Android declares `USE_BIOMETRIC`, granted at install. `"biometrics": false` leaves both out: `availability()` then says `notAllowed` and `authenticate` rejects with `NotAllowedError`. See [Permissions](app-config.md#permissions).

### Trying it in a simulator or emulator

`examples/native-offline`'s Vault tab uses every part of it.

- **iOS Simulator.** Features > Face ID > Enrolled, then Matching Face or Non-matching Face while the prompt is up. From a script: `xcrun simctl spawn <device> notifyutil -s com.apple.BiometricKit.enrollmentChanged 1` and `notifyutil -p com.apple.BiometricKit.enrollmentChanged` to enroll (`0` to remove it), `notifyutil -p com.apple.BiometricKit_Sim.pearl.match` (or `.nomatch`) to answer the prompt. The Simulator's Keychain doesn't enforce access controls by itself, so the glue asks LocalAuthentication first and reads with what it evaluated; on a device the Keychain checks it too.
- **Android emulator.** Set a screen lock (`adb shell locksettings set-pin 1111`), enroll a fingerprint in Settings > Security, touching the sensor with `adb -e emu finger touch 1` (then `adb -e emu finger remove`) until it is added, and answer the prompt the same way; `finger touch 2` is a finger that isn't enrolled. The prompt is a secure window, so screenshots show it black.

## Signing in with a browser

`openAuthSession(url, callbackScheme, options)` in `@ternkit/tern/device` opens a sign-in page, such as an OAuth or OpenID Connect authorization URL, in the system's browser, and resolves to the URL the page redirected to with the app's callback scheme. The app reads the code from it and exchanges it for tokens, usually with PKCE, as a native OAuth client does:

```js
import { openAuthSession } from '@ternkit/tern/device';

const state = crypto.randomUUID();
const back = await openAuthSession(
  `https://id.example.com/authorize?client_id=shelf&redirect_uri=com.example.shelf:/done&state=${state}&code_challenge=…`,
  'com.example.shelf',
);
if (back === null) return; // the user closed the page
const q = new URL(back).searchParams;
if (q.get('state') !== state) throw new Error('state');
const code = q.get('code');
```

- It resolves to `null` when the user closes the page without signing in.
- The page shares the browser's cookies, so a user signed in there needn't sign in again. With `{ ephemeral: true }` it shares none and keeps none.
- `callbackScheme` must be one of the app's schemes, tern.json's `mobile.scheme` or `mobile.schemes` (see [App configuration](app-config.md)). Android needs it to bring the callback back to the app; iOS hands it to the session directly.
- One sign-in at a time: another call while one is open rejects with `InvalidStateError`. A URL that isn't http or https, or a scheme that isn't a scheme, throws `TypeError`.
- In a browser it rejects with `NotSupportedError`: a web app sends the user to the sign-in page and back.

| | iOS | Android |
|---|---|---|
| The page | `ASWebAuthenticationSession`, a browser sheet over the app; iOS first asks the user whether the app may use the site to sign in (not for an ephemeral session) | A Custom Tab of the default browser (Chrome and most others), over the app; a browser without Custom Tabs opens the page itself |
| The callback | The session ends when the page redirects to the scheme; the link never reaches the app's router | The redirect opens the app as a link to its scheme; the module takes it before the router does, and the browser tab closes |
| Closed without signing in | The sheet's Cancel | Coming back to the app (back, or the tab's close button) without the callback |
| `ephemeral` | `prefersEphemeralWebBrowserSession` | Custom Tabs' ephemeral browsing where the browser has it; other browsers ignore it and share cookies |

A link to the callback scheme that comes while no sign-in is open is an ordinary [deep link](navigation.md#deep-links): it opens its route. `examples/native-offline`'s About tab signs in with a stand-in page, `go run ./signinpage` (on the Android emulator, after `adb reverse tcp:8765 tcp:8765`).

## Scanning QR codes

`scanQR(options)` in `@ternkit/tern/device` opens a full-screen camera view and resolves to the text of the first QR code it reads, or `null` when the user closes it. It is a native module ([`mobile/modules/qrscanner`](../../mobile/modules/qrscanner)) that every app has. Tern UI's [`QRScanner`](../ui.md#qr-codes) calls it in the app and falls back to a paste field, so most apps use that instead.

```js
import { scanQR } from '@ternkit/tern/device';

try {
  const text = await scanQR({ prompt: 'Scan the invite on your other device' });
  if (text === null) return; // closed
  join(text); // untrusted: check it is one of your links
} catch (e) {
  if (e.name === 'NotFoundError') showPasteField(); // no camera
  else if (e.name === 'NotAllowedError') explainCameraAccess();
  else showPasteField();
}
```

| | iOS | Android |
|---|---|---|
| The scanner | `AVCaptureMetadataOutput` reading `.qr` from the back camera, in a full-screen view with a viewfinder, `prompt` under it and a close button (`cancel` is its accessible name); a code read plays the success haptic | Not yet: `scanQR` rejects with `NotSupportedError` |
| Permission | The first scan asks for the camera, with `mobile.permissions.camera`'s reason | |

It rejects with an error whose `name` says why:

| Name | When |
|---|---|
| `NotFoundError` | The device has no camera, such as the iOS Simulator |
| `NotAllowedError` | The user refused the camera, or turned it off in Settings, or tern.json's `mobile.permissions.camera` is `false` |
| `InvalidStateError` | A scanner is already open |
| `NotSupportedError` | On Android, and in a browser |
| `OperationError` | Anything else, such as a camera that can't start |

`scanQRAvailability()` says beforehand whether `scanQR` can open the scanner: `{ available: true }`, or `{ available: false, reason }` with `noCamera`, `notAllowed` (refused before, or `mobile.permissions.camera` is `false`) or `notSupported` (Android, a browser). `QRScanner` uses it to show its scan button only where it works.

Android has no QR reader in the platform: scanning there would mean Google Play services' code scanner, which needs Play, or a decoder library such as ZXing with the camera in every app. Until one is added, Android apps take an invite as a link (an [App Link](navigation.md#deep-links) that another phone's camera app opens) or through `QRScanner`'s paste field. In a browser, `QRScanner` uses `getUserMedia` and `BarcodeDetector` where the browser has them.

See [Invite links and QR codes](navigation.md#invite-links-and-qr-codes) for the whole pattern: a link, its code, and the app that opens it.

## Storage

`localStorage` keeps its strings in `localStorage.json` in the app's data directory. It is written after each turn of the app's JavaScript, not on each `setItem` (a loop of `setItem` calls is one write), and off the main thread. Its quota is 5 million UTF-16 code units of keys and values, as in browsers; past it, `setItem` throws `QuotaExceededError`. Keys are readable as properties (`localStorage.count`).

`sessionStorage` lasts as long as the process. It survives a reload in `tern native dev`, as a browser tab's does across reloads.

An app has one window, so the `storage` event, which reports changes made in other windows, never fires.

For secrets such as tokens, use [secure storage](modules.md#secure-storage) instead: `localStorage` is a plain file in the app's container.

## Opening a file

`openFile` from `@ternkit/tern/device` shows a file the app has, such as an attachment or an export, in the system's preview, from which the user can share, print or save it:

```ts
import { openFile } from '@ternkit/tern/device';

await openFile(blob, { name: 'invoice.pdf', type: 'application/pdf' }); // a Blob or File
await openFile('/files/42/invoice.pdf'); // a URL: fetched with the app's cookies, as fetch does
await openFile(URL.createObjectURL(blob)); // an object URL or a data: URL
```

| | |
|---|---|
| iOS | Quick Look (`QLPreviewController`), with its share button; the share sheet for a type Quick Look can't show. |
| Android | The app that opens the type (`ACTION_VIEW` with a read-only `content:` URI), or the share sheet when none does. |
| Browser | A download, as a link with `download` does; a URL of another origin opens in a new tab. |

The file is written to the app's cache directory first, under its name: `options.name`, else the File's name, else an `http(s)` URL's last segment, else one for its type (`image.jpg`); a name without an extension gets its type's. `options.type` picks the app on Android; by default the Blob's type, else the response's `Content-Type`. The promise resolves when the user closes the preview (natively), and rejects with `InvalidStateError` while another file is open, `NotFoundError` when the file is gone, `NetworkError` when the URL doesn't load, and `NotSupportedError` when Android has no app and no share sheet for it.

A link with `download` to the app's server, or to an object URL (`URL.createObjectURL`), does the same: `<a href="/files/42/invoice.pdf" download>` opens the file in the preview instead of the system's browser. A `download` link to another site still opens in the browser.

## Saving to Photos

`saveToPhotos` from `@ternkit/tern/device` adds an image or a video to the device's photo library, such as a chat's photo the user wants to keep. It takes the same sources and options as `openFile`:

```ts
import { saveToPhotos } from '@ternkit/tern/device';

await saveToPhotos('/files/42/sunset.jpg', { name: 'sunset.jpg', type: 'image/jpeg' });
await saveToPhotos(blob); // the Blob a fetch gave: saved as image.jpg
```

| Source | |
|---|---|
| A `Blob` or `File` | Its bytes, or a picked file copied on disk. Its type is the Blob's unless `options.type` says otherwise. |
| An object URL (`URL.createObjectURL`) | The Blob it was made of: in Tern Native a `data:` URL, or a picked file's `file:` URL. |
| A `data:` URL | Its bytes and media type, base64 or percent-encoded. |
| An `http(s)` URL or a path | Fetched with the app's cookies, as `fetch` does; the type is the response's `Content-Type`. |

The file needs a name with an extension, which Photos goes by: `options.name`, else the File's name, else an `http(s)` URL's last segment, else one for its type (`image.jpg`, `video.mp4`). A name without an extension gets its type's (`photo` and `image/jpeg` make `photo.jpg`). A `blob:` URL, which only a browser makes, rejects with `NetworkError`.

| | |
|---|---|
| iOS | `PHPhotoLibrary`, with add-only access: the first save asks, with the reason from tern.json's `mobile.permissions.photos` (see [App configuration](app-config.md)). Without that entry it rejects with `NotAllowedError`, as it does when the user declines. |
| Android | `MediaStore`, into Pictures or Movies under the app's name, with no permission (Android 10 and later; earlier versions reject with `NotSupportedError`). |
| Browser | A download, as `openFile` does. |

It rejects with `NotSupportedError` for a type other than `image/*` or `video/*`, and with the errors `openFile` gives for a source that doesn't load.

## The device

`deviceInfo()` from `@ternkit/tern/device` says what the app runs on, for a settings page, a support form or a crash report. It is synchronous and never throws:

```ts
import { deviceInfo } from '@ternkit/tern/device';

const d = deviceInfo();
// { platform: 'ios', model: 'iPhone 15 Pro', systemName: 'iOS', systemVersion: '18.2',
//   appVersion: '1.4.0', appBuild: '42' }
```

| Field | iOS | Android | Mac | Browser |
|---|---|---|---|---|
| `platform` | `'ios'` (iPad too) | `'android'` | `'mac'` | `'web'` |
| `model` | The marketing name, such as `iPhone 15 Pro` for `iPhone16,1`; an identifier the table doesn't know yet stays as it is. The Simulator reports the model it simulates | Manufacturer and model, such as `Google Pixel 8` | The Mac's model identifier, such as `Mac15,3` | What the user agent tells: `iPhone`, `iPad`, an Android phone's model when the browser still sends it, `Mac`, `Windows` or `Linux`; else empty |
| `systemName`, `systemVersion` | `iOS` (`iPadOS` on an iPad), `18.2` | `Android`, `15` | `macOS`, `15.2` | From the user agent; empty where browsers freeze it (macOS stays `10.15.7`, Android `10` with a reduced user agent) |
| `appVersion`, `appBuild` | `CFBundleShortVersionString`, `CFBundleVersion` | `versionName`, `versionCode` | As on iOS | Not set |

Browsers hide the device on purpose, so on the web treat every field but `platform` as a hint. Don't use `model` to decide what the app can do: ask for the feature (`'share' in navigator`, `matchMedia`) instead.

## Network and language

`navigator.onLine` follows the phone's network, and `online` and `offline` fire on `window` when it changes. `navigator.language` and `navigator.languages` are the phone's preferred languages, as BCP 47 tags, with the [app's language](#the-apps-language) first if it set one. Requests to the app's server and `fetch` send them as `Accept-Language`, as a browser does, unless the app sets the header itself.

### The app's language

An app that knows its user's language, such as the language of their account, sets it with `setLocale` from `@ternkit/tern`, the same call that switches the locale on the web. It overrides the phone's language until the app sets another one, also after a restart; `setLocale('')` goes back to the phone's.

```ts
import { setLocale } from '@ternkit/tern';

await setLocale(account.language); // 'de', 'pt-BR', …
```

It works with or without `src/locales`. What follows it:

| | At once | From the next launch |
|---|---|---|
| `navigator.language`, `navigator.languages` | It comes first | |
| `Intl`'s default locale, `toLocaleString()` | The language with the phone's region (`de` on a phone set to the US region formats as `de-US`: 24-hour times, German month names); a tag with a region (`en-GB`) as it is | |
| `src/locales`' messages and `t()` | The closest locale the app has; the page's data loads again | |
| Tern's own texts (the file input's button and menu) | Yes | |
| The app's server | `Accept-Language` asks for it, so kit's locale follows it (a `locale` cookie the server set still wins) | |
| The system's own views in the app (the text menu's Copy and Paste, AutoFill, the camera, the document picker) | Android 13 and later: yes, as the per-app language setting does | iOS: yes. iOS reads the app's language (`AppleLanguages` in its defaults, which the Settings app's per-app language sets too) when the app starts |
| `mobile.dir: "auto"` | | Yes |

The app's languages, `mobile.locales` or `src/locales` (see [App configuration](app-config.md#languages)), are what iOS and Android offer in the phone's settings for the app; `setLocale` can set another one, but the system's views fall back to the app's first language for it.

## Numbers and dates: Intl

`Intl` and the methods that use it format as a browser does, with the phone's region format and time zone as the defaults:

```js
(2762.09).toLocaleString('de-DE', { style: 'currency', currency: 'EUR' }); // "2.762,09 €"
(2762.09).toLocaleString(undefined, { style: 'currency', currency: 'EUR' }); // the phone's format
new Date().toLocaleDateString(undefined, { day: 'numeric', month: 'long', year: 'numeric' });
new Intl.DateTimeFormat().resolvedOptions(); // { locale: 'de-DE', timeZone: 'Europe/Berlin', … }
```

The default locale is the phone's region format (or the [app's language](#the-apps-language) with the phone's region, once the app set one), which can differ from its language: English with the region Germany formats numbers and dates the German way, as Safari and Chrome on the phone do. iOS takes it from the Language & Region setting (`AppleLocale`), Android from the format locale. The time zone is the phone's, with its daylight saving rules.

Neither engine has the platform's `Intl` (QuickJS has none, and a release build has no JavaScript engine), so Tern brings its own, the one Tern's server renderer uses: CLDR 47's data for these locales, taken from Node's ICU when Tern was built, and checked against Node in Tern's tests.

| Locales | |
|---|---|
| `en-US`, `en-GB`, `de-DE`, `de-AT`, `de-CH`, `fr-FR`, `es-ES`, `it-IT`, `nl-NL`, `pt-BR`, `ja-JP` | As Node prints them, character for character (no-break spaces included), for the options below |
| Other regions of these languages | The language's data: `fr-CA` formats as `fr-FR`, `es-MX` as `es-ES`, `pt-PT` as `pt-BR`. English outside the Americas and the Philippines formats as `en-GB`, `de-LI` as `de-CH` |
| Other languages | The default locale's format, as a browser falls back to its own |

What is there:

- `Intl.NumberFormat`, also through `Number.prototype.toLocaleString` and `BigInt.prototype.toLocaleString`: decimal, `percent` and `currency` (symbol, narrow symbol or code; 19 currencies have a symbol, others show their code), digits options, `signDisplay`, `useGrouping`, `notation: 'compact' | 'scientific' | 'engineering'`, `formatToParts`, `resolvedOptions`.
- `Intl.DateTimeFormat`, also through `Date.prototype.toLocaleString`, `toLocaleDateString` and `toLocaleTimeString`: every combination of `weekday`, `year`, `month`, `day`, `hour`, `minute` and `second`, `hour12` and `hourCycle`, `dateStyle` and `timeStyle`, `timeZoneName: 'short'`, `formatToParts`, `resolvedOptions`; `timeZone` `UTC`, `Etc/GMT±n` or an offset such as `+01:00`.
- `Intl.PluralRules` (cardinal, and ordinal for English, French and Italian), `Intl.RelativeTimeFormat`, `Intl.ListFormat`, `Intl.Collator` and `String.prototype.localeCompare`, `Intl.Locale`, `Intl.getCanonicalLocales`, `supportedLocalesOf`. `Intl.Segmenter` splits into code points only.

What isn't, or is approximate:

- A `timeZone` other than UTC, a fixed offset or the phone's own is formatted in the phone's zone: there is no time zone database in JavaScript. Long zone names are `GMT+01:00` rather than `Mitteleuropäische Normalzeit`.
- `style: 'unit'`, `currencyDisplay: 'name'` (the code instead), `era`, `dayPeriod`, `fractionalSecondDigits`; `formatRange` joins the two dates instead of sharing their common fields.
- `Collator` sorts Latin letters, accents, case and digits as ICU does (ä after a, ß as ss); other scripts and the order among punctuation are approximate.
- In `tern native dev` on Android, QuickJS's local time may be UTC whatever the phone's zone (a release build uses the phone's).

The data adds about 150 KB to the JavaScript bundle and about 0.4 MB to the app's binary. A locale's data is read when the app first formats with it. To format in a locale outside the list exactly, format on your server and send the string.

## Media queries from script

`matchMedia(query)` evaluates the query with Go's media queries, against the same screen and settings the CSS sees: width and height, `prefers-color-scheme`, `prefers-reduced-motion`, `prefers-contrast` and `display-mode: native` (see [Styling and layout](styling.md)). A list with a `change` listener (or `onchange`) hears changes, such as the phone switching to dark mode:

```js
const dark = matchMedia('(prefers-color-scheme: dark)');
dark.addEventListener('change', (e) => console.log('dark now:', e.matches));
```

## Crash reports

When the app crashes, it leaves a report on the phone, and the next start can send it to the app's own server. Nothing goes to Tern or to any other service.

What leaves a report:

- **A Go panic or fatal error**, in the app's compiled code (the Svelte components and the app's JavaScript run as Go) or in Tern's Go code, on any goroutine. The Go runtime writes its crash output, the panic and every goroutine's stack.
- **A crash in the iOS host**: an uncaught Objective-C exception (its name, reason and stack), a Swift runtime error such as a force unwrap of `nil` or an index out of range (`SIGTRAP`), and `abort()` (`SIGABRT`), with the crashing thread's stack and the app's load address for symbolicating it with its dSYM (`atos -l`).
- **A crash in the Android host**: an uncaught Java exception on any thread, with its stack.

What doesn't: an exception in the app's JavaScript that it catches or that an event handler throws (that is an error, not a crash: the app keeps running), a bad memory access in Swift or in a native library (the system's crash log and Android's tombstones have those), and a phone that kills the app for memory.

The next start turns the crash into a report, and the app reads it with `crashes.pending()`:

```svelte
<script>
  import { crashes } from '@ternkit/tern/device';

  $effect(() => {
    (async () => {
      for (const r of await crashes.pending()) {
        const res = await fetch('/native/crashes', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(r) });
        if (res.ok) await crashes.remove(r.id);
      }
    })();
  });
</script>
```

Or let the app send them itself: with `"crashReports": "/native/crashes"` in tern.json's `mobile` section, every start posts each pending report as JSON to that path on the app's server (`mobile.server`), with the app's cookies, and removes the ones the server answers with a 2xx status. The rest wait for the next start, so a report made offline isn't lost. The value must be a path on the app's server; tern.json can't name another host.

A route that takes them, as a `server.go` in `src/routes/native/crashes`:

```go
package crashes

import (
	"log/slog"

	"github.com/Unfield/Tern/kit"
)

// A crash can come before anyone signed in.
var Access = kit.Public

type Report struct {
	ID      string `json:"id"`
	Time    string `json:"time"`
	Kind    string `json:"kind"`
	Message string `json:"message"`
	Stack   string `json:"stack"`
	App     string `json:"app"`
	Version string `json:"version"`
	Build   string `json:"build"`
	OS      string `json:"os"`
	Device  string `json:"device"`
}

// POST logs a crash of the native app.
func POST(ctx *kit.Ctx, in Report) (struct{}, error) {
	slog.Error("native app crashed", "kind", in.Kind, "message", in.Message, "version", in.Version, "os", in.OS, "device", in.Device, "stack", in.Stack)
	return struct{}{}, nil
}
```

In a browser, `crashes.pending()` resolves to an empty list, so the same component runs there.

### What a report contains

| Field | Example |
|---|---|
| `id` | `20261218T100405Z-63a1124b`: the time and a random suffix, for `crashes.remove`. |
| `time` | `2026-12-18T10:04:05Z`, when the app crashed (UTC). |
| `kind` | `go`, `swift` or `java`. |
| `message` | `panic: runtime error: index out of range [3] with length 2`, `SIGTRAP`, `java.lang.IllegalStateException: …` |
| `stack` | The stack trace: every goroutine's for Go (up to 64 KB), the crashing thread's for a host. |
| `app`, `version`, `build` | The app's name, version and build number when it crashed. |
| `os` | `iOS 18.2`, `Android 15 (API 35)`. |
| `device` | The model: `iPhone16,1`, `Google Pixel 8`. |

**Privacy.** A report has no user data unless the code that crashed put some in the message: no view contents, no form values, no cookies, no account, no device or advertising identifier, no location, no IP address (the server sees that of any request). A Go stack lists function names, source paths of the machine that built the app, and arguments as raw machine words; a message such as `panic: bad title "…"` contains whatever the code formatted into it. Reports stay in the app's data directory (`Application Support/tern/crashes` on iOS, `files/tern/crashes` on Android), at most the 20 newest, until the app removes them; uninstalling the app deletes them. If you send them, say so in your privacy policy (App Store privacy labels list crash data under "Diagnostics", Google Play's data safety form under "App info and performance"), and keep them on your server only as long as you need them.

## Permissions

The build declares what these APIs need, `location`, `camera` and `biometrics`, with default reasons that tern.json's `mobile.permissions` can replace or turn off. Turned off, the API fails with a permission error. See [Permissions](app-config.md#permissions).

## Limits

- Shared files are limited to 64 files and 256 MB per share; a file made in memory is held in memory until Go has written it.
- The clipboard is text only (`text/plain`).
- Passkeys only: no passwords or federated credentials through `navigator.credentials`, no conditional mediation (passkeys offered in a field's autofill), no `signal` to cancel a request once the sheet is up, no extensions (`prf`, `largeBlob`), and nothing below Android 14.
- No Web Bluetooth, NFC, USB, sensors (`DeviceOrientationEvent`, `DeviceMotionEvent`), `getUserMedia` or wake lock. A [native module](modules.md) covers what you need.
- Picked files can be read into memory up to 64 MB each.

Screenshots: `examples/native-todo/screenshots/webapis-ios-*.png` (`geolocation`, `watch`, `clipboard`, `share`, `picker`, `photo`, `storage`) and `webapis-android-*.png` (the same, plus `permission`, `camera`, `camera-photo` and `offline`).
