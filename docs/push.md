# Push notifications (server)

Package `push` sends push notifications from a Tern server. One API covers browsers (Web Push) and Tern Native apps (APNs on iOS, Web Push through UnifiedPush on Android): the app subscribes with `pushManager.subscribe`, posts the subscription to the server, and the server sends to it. The client side is in [Tern Native: notifications and push](native/notifications.md) and, for browsers, in [Service workers](guide.md#service-workers).

```go
sender, err := push.FromSettings(s.Push)

sub, err := push.ParseSubscription(body) // what the app posted
err = sender.Send(ctx, sub, push.Message{Title: "Lieferung", Body: "Ist da.", URL: "/orders/42"})
if errors.Is(err, push.ErrGone) {
	// The app was removed or the permission revoked: delete the subscription.
}
```

## Settings

The keys come from the environment, as `push.Settings` in the app's settings struct ([Settings and secrets](guide.md#settings-and-secrets)). Every key is a `settings.Secret`, so it never shows in logs. Set what you use; a provider with some of its settings but not all fails at startup.

| Setting | What |
|---|---|
| `PUSH_VAPID_PRIVATE_KEY` | Web Push: the VAPID private key, base64url (`push.GenerateVAPIDKeys`) |
| `PUSH_VAPID_SUBJECT` | Web Push: a contact for the push services, `mailto:ops@example.com` or an `https:` URL |
| `PUSH_APNS_KEY` | APNs: the `.p8` file's contents, from the Apple Developer account's Keys page |
| `PUSH_APNS_KEY_ID` | APNs: the key's id |
| `PUSH_APNS_TEAM_ID` | APNs: the team id |
| `PUSH_APNS_TOPIC` | APNs: the app's bundle id |
| `PUSH_FCM_SERVICE_ACCOUNT` | FCM, optional: a Firebase service account's JSON key |

```go
type Settings struct {
	DatabaseURL string `env:"DATABASE_URL,required"`
	Push        push.Settings
}
```

Make the VAPID keys once, keep the private key with the app's other secrets, and give the public key to the app as `applicationServerKey` (`sender.VAPIDPublicKey()` returns it):

```go
priv, pub, err := push.GenerateVAPIDKeys()
```

`push.New(push.Config{...})` takes the same keys from code instead, for tests and for keys kept elsewhere.

## Storing subscriptions

A subscription is what `PushSubscription.toJSON()` gives: `{"endpoint", "expirationTime", "keys": {"p256dh", "auth"}}`. Check it with `push.ParseSubscription` before storing it, and keep one row per endpoint. An endpoint identifies a device, so store it as personal data: [`sealed.String`](guide.md#encrypted-fields) encrypts it in the database, with `sealed.Blind(endpoint)` beside it to find the row again.

```go
// src/routes/push/subscribe/server.go
package subscribe

var Access = kit.SignedIn

func POST(ctx *kit.Ctx) error {
	body, err := io.ReadAll(io.LimitReader(ctx.Request.Body, push.MaxSubscription+1))
	if err != nil {
		return err
	}
	sub, err := push.ParseSubscription(body)
	if err != nil {
		return kit.Error(http.StatusBadRequest, err.Error())
	}
	hash, err := sealed.Blind(sub.Endpoint)
	if err != nil {
		return err
	}
	raw, _ := json.Marshal(sub)
	_, err = db.ExecContext(ctx, `INSERT INTO push_subscriptions (endpoint_hash, user_id, subscription)
		VALUES (?, ?, ?) ON CONFLICT (endpoint_hash) DO UPDATE SET user_id = excluded.user_id, subscription = excluded.subscription`,
		hash, accounts.Current(ctx).ID, sealed.String(raw))
	if err != nil {
		return err
	}
	ctx.Writer().WriteHeader(http.StatusNoContent)
	return nil
}
```

The app posts it after subscribing:

```js
const sub = await pushManager.subscribe({ userVisibleOnly: true, applicationServerKey: data.vapidKey });
await fetch('/push/subscribe', { method: 'POST', body: JSON.stringify(sub) });
```

## Sending

An action that notifies a user on all of their devices:

```go
var Actions = kit.Actions{
	"ship": kit.Action(func(ctx *kit.Ctx) (any, error) {
		order := ... // the order that shipped
		msg := push.Message{Title: "Versandt", Body: order.Name + " ist unterwegs.", Tag: "order-" + order.ID, URL: "/orders/" + order.ID}
		for _, s := range subscriptionsOf(ctx, order.UserID) {
			if err := sender.Send(ctx, s.Sub, msg); errors.Is(err, push.ErrGone) {
				deleteSubscription(ctx, s.Hash)
			} else if err != nil {
				slog.WarnContext(ctx, "push", "err", err)
			}
		}
		return nil, nil
	}),
}
```

Sending from a request makes the user wait for the push services. To send in the background with retries, use a [jobs](guide.md#background-jobs) queue: `push.Job` registers the `push.send` kind, retries failures (five attempts), and calls its `gone` function for a subscription that is gone instead of retrying it.

```go
sendPush := push.Job(q, sender, func(ctx context.Context, sub push.Subscription) error {
	return deleteSubscriptionByEndpoint(ctx, sub.Endpoint)
})
_, err = sendPush.Enqueue(ctx, push.Delivery{Subscription: sub, Message: msg})
```

## Messages

| Field | What |
|---|---|
| `Title`, `Body` | What the notification shows. A message without a title is data-only: nothing shows, and the app's `push` listeners run, in a Tern Native app also when it isn't running (see [Background pushes](native/notifications.md#background-pushes)) |
| `Tag` | A new notification replaces a shown one with the same tag (Web Push's `Topic` header, APNs' `apns-collapse-id` and `thread-id`) |
| `URL` | Where a tap opens the app, such as `/orders/42` |
| `Data` | Anything else, as JSON |
| `TTL` | How long the push service keeps the message for a device that is offline; 24 hours if zero |
| `Urgency` | `very-low`, `low`, `normal` (the default) or `high`; low ones may wait for the device to wake |
| `Badge` | The app icon's badge, `0` to clear it: the number on iOS, the notifications' number on Android (see [The badge](native/notifications.md#the-badge)) |
| `Sound` | iOS: the sound, `"none"` for none |
| `Image` | A picture the notification shows, an `https` URL. On iOS the app's notification service extension downloads it (APNs gets `mutable-content`) |
| `Icon` | The large icon, on Android and in browsers |
| `Actions` | Up to three buttons, `push.Action{Action, Title, Type, Placeholder, Foreground, Destructive}`; `Type: "text"` is a text field. A tap is a `notificationclick` with the action's id and the typed `reply` |
| `Category` | iOS: a notification category the app registered itself, for a message without `Actions` |
| `Background` | Also run the app's `push` listeners for a message that shows; iOS throttles these |

A message with an image, icon, actions or a category needs a title; `Send` checks this, the number of actions and their types before sending.

The app gets Tern's notification payload, the same JSON on every platform:

```json
{ "title": "Versandt", "body": "Lampe ist unterwegs.", "tag": "order-7", "url": "/orders/7", "data": { "id": 7 },
  "image": "https://example.com/lampe.jpg", "icon": "…", "badge": 1, "background": true,
  "actions": [{ "action": "track", "title": "Verfolgen" }] }
```

Each platform gets it as follows:

| | What is sent |
|---|---|
| Web Push (browsers, UnifiedPush on Android) | Exactly this JSON, encrypted; a service worker reads it with `event.data.json()` and passes `actions`, `image`, `icon` to `showNotification`. Tern Native's Android host shows it itself |
| APNs | `{"aps": {"alert": {"title", "body"}, "thread-id", "sound": "default", "badge", "category", "mutable-content": 1, "content-available": 1}, "tern": {"tag", "url", "data", "image", "actions"}}`, which Tern Native's iOS host turns back into the payload above. `mutable-content` is set when there are actions or an image, `content-available` for `Background` |
| FCM | A data message: the payload as the data field `tern`, with no FCM `notification`, so Tern Native's Android host gets every message, also in the background, and shows it with its image, actions and badge. `collapse_key` is the tag; priority is high for a message with a title, normal for a data-only one |

A data-only message is `content-available` on APNs, sent with `apns-push-type: background` and priority 5, which iOS may delay or drop. Browsers require a service worker to show a notification for every push (`userVisibleOnly`), so data-only messages are for native apps.

A Web Push payload is at most 3993 bytes once encoded as JSON, an APNs payload 4096 bytes; larger messages fail before sending. Send an id in `Data` and load the rest when the app opens.

## Endpoints

The subscription's endpoint decides how a message goes:

| Endpoint | Sent with |
|---|---|
| `https://api.push.apple.com/3/device/<token>`, `https://api.sandbox.push.apple.com/3/device/<token>` | APNs over HTTP/2, with token authentication: a JWT signed with the `.p8` key (ES256), renewed every 50 minutes. Tern Native's iOS app gives this endpoint; the sandbox for development builds |
| `https://fcm.googleapis.com/v1/projects/<project>/messages:send#<token>` | The FCM HTTP v1 API, with an OAuth token for the service account. Tern Native's Android app gives this endpoint when it is built with `mobile.android.fcm` and the phone has Google Play services. The registration token is the fragment; the project must be the service account's |
| any other `https` URL | Web Push (RFC 8030): browsers' push services and UnifiedPush distributors, with VAPID (RFC 8292) and the message encrypted for the subscription's keys (RFC 8291, `aes128gcm`) |

Without `mobile.android.fcm`, or on a phone without Google Play services, Tern's Android host receives push through [UnifiedPush](https://unifiedpush.org), whose endpoints are Web Push endpoints, so VAPID keys cover browsers and those phones. See [Android: FCM or UnifiedPush](native/notifications.md#android-fcm-or-unifiedpush). Chrome's own endpoints on `fcm.googleapis.com/fcm/send/` are Web Push too.

Web Push endpoints come from browsers, so the server treats them as untrusted URLs: requests go through [safehttp](guide.md#requests-to-addresses-users-give), which connects only to public addresses on port 443 and follows no redirects. APNs and FCM requests go only to Apple's and Google's hosts.

## Errors

- `errors.Is(err, push.ErrGone)`: the subscription no longer exists. The push service answered 404 or 410, APNs said `Unregistered` or `BadDeviceToken`, FCM `UNREGISTERED`. Delete it.
- `errors.Is(err, push.ErrNotConfigured)`: no keys for the subscription's kind, such as an APNs endpoint without `PUSH_APNS_*`.
- `*push.Error` has the service's `Status`, its `Reason` (such as `DeviceTokenNotForTopic` or `TooManyRequests`) and `RetryAfter` when it asked to wait.

An expired APNs provider token is renewed and the message sent again once. Errors never include the keys.

## Testing

`push.Config` takes `APNs.BaseURL`, `FCM.TokenURL` and `FCM.BaseURL`, and `HTTP` and `WebPushHTTP` clients, so tests send to an `httptest` server. Package `push/webpush` encrypts and decrypts Web Push messages (`webpush.GenerateKeys`, `Encrypt`, `Decrypt`), to read what a test server received. Package `push`'s own tests do this for APNs (an HTTP/2 server that checks the JWT), Web Push and FCM; no test calls Apple or Google.

## Not yet

- Sending to many subscriptions at once: send them one by one, or enqueue a job each.
- APNs certificate authentication (`.p12`): token authentication only.
- Live Activities and VoIP pushes.
