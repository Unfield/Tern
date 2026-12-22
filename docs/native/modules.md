# Native modules

When an app needs something that neither the web's APIs nor `@ternkit/tern/device` cover, it writes a native module: a Go package with the module's logic, plus a little Swift and Java glue that calls the system API on each platform. The logic is written once, in Go, and tested with `go test`; the glue only reads or does what the platform offers and reports back.

A module also declares the permissions and Info.plist or manifest entries it needs, and the build adds them to the app. The design and the alternatives that were considered are in [ADR 0035, milestone 3](../adr/0035-native-gestures-and-device-apis.md#milestone-3-app-config-permissions-and-native-modules).

## Using a module from Svelte

From Svelte a module is an object with async functions and events, from `nativeModule(name)` in `@ternkit/tern/device`:

```svelte
<script>
  import { nativeModule } from '@ternkit/tern/device';

  const battery = nativeModule('battery');
  let power = $state(null);
  let error = $state('');

  $effect(() => {
    battery.state().then((s) => (power = s), (e) => (error = `${e.name}: ${e.message}`));
    return battery.on('change', (s) => (power = s)); // on returns the function that stops listening
  });
</script>

{#if !battery.available}
  <p>The battery is shown in the app.</p>
{:else if power}
  <p>{power.percent < 0 ? 'Unknown' : `${power.percent} %`}{power.charging ? ', charging' : ''}{power.low ? ' (low)' : ''}</p>
{:else if error}
  <p>{error}</p>
{/if}
```

- Each function returns a promise of its Go function's result. It rejects with an `Error` whose `name` is the one the module chose (`TypeError`, `NotAllowedError`, …); see [Errors](#errors).
- `on(event, fn)` listens to an event and returns a function that stops listening. The module hears when the first listener arrives and the last one leaves, so it can watch the platform only while someone listens.
- `available` is `false` in a browser. There every call rejects with `NotSupportedError` and `on` never calls back, so a component that uses a module still renders on the web.

### Types

The build writes `.tern/native/modules.d.ts`, which types every module from its Go signatures; the tsconfig Tern generates includes it. With it, `battery.state()` is a `Promise<{ level: number; percent: number; charging: boolean; status: string; low: boolean }>` in the editor, `on('change', …)` knows the event's value, and a misspelled function is a type error. The file is written by `tern native build` and `tern native dev`.

Without the generated file, pass the type yourself: `nativeModule<MyModule>('name')`.

## Write your own module

This walks through [`examples/native-todo/native/battery`](../../examples/native-todo/native/battery), a module with a Go part and a part per platform: the battery's level and state, and an event when they change. The glue reports what the platform says; Go turns that into one `State` for both platforms and decides when the battery is low.

### 1. The package

A module is a Go package that exports a `Module`, with the glue in `ios/` and `android/` next to it:

```
native/battery/
  battery.go                  package battery: var Module = &module.Module{...}
  battery_test.go
  ios/BatteryModule.swift     final class BatteryModule: TernModule
  android/BatteryModule.java  public final class land.tern.example.BatteryModule extends TernModule
```

It can live in the app's own Go module, as here, or in a Go module of its own that apps add with `go get` (see [Sharing a module](#sharing-a-module)). Its only Tern dependency is `github.com/Unfield/Tern/mobile/module`, which uses nothing but the standard library.

### 2. The Go side

The `Module` value is the manifest: the name JavaScript uses, the glue classes, the permissions, and a `Setup` that registers functions and events. It is the same pattern as a web [plugin](../guide.md#plugins)'s `kit.Plugin`, whose `Setup` registers routes and hooks: Go code the compiler checks and tests can use, not a separate config file.

```go
// Package battery is the battery's level and whether it charges, and an
// event when either changes.
package battery

import (
	"encoding/json"
	"math"

	"github.com/Unfield/Tern/mobile/module"
)

// State is the battery's state, as the app sees it.
type State struct {
	Level    float64 `json:"level"`    // 0 to 1; -1 when the phone doesn't say (the iOS Simulator)
	Percent  int     `json:"percent"`  // Level in whole percent; -1 when unknown
	Charging bool    `json:"charging"` // charging, or full on the charger
	Status   string  `json:"status"`   // unknown, unplugged, charging or full
	Low      bool    `json:"low"`      // under 20 percent without a charger
}

// reading is what the glue reports.
type reading struct {
	Level  float64 `json:"level"`
	Status string  `json:"status"`
}

// state turns the glue's reading into a State.
func state(r reading) State {
	s := State{Level: r.Level, Percent: -1, Status: r.Status}
	switch r.Status {
	case "charging", "full", "unplugged":
	default:
		s.Status = "unknown"
	}
	if r.Level >= 0 && r.Level <= 1 {
		s.Percent = int(math.Round(r.Level * 100))
	} else {
		s.Level = -1
	}
	s.Charging = s.Status == "charging" || s.Status == "full"
	s.Low = s.Percent >= 0 && s.Percent < 20 && !s.Charging
	return s
}

// Module is the battery module; tern.json lists its package in mobile.modules.
var Module = &module.Module{
	Name:    "battery",
	IOS:     module.IOS{Class: "BatteryModule"},
	Android: module.Android{Class: "land.tern.example.BatteryModule"},
	Setup: func(s *module.Setup) {
		// state() asks the glue and returns the State.
		s.Func("state", func(c *module.Ctx) (State, error) {
			var r reading
			if err := c.NativeInto(&r, "read"); err != nil {
				return State{}, err
			}
			return state(r), nil
		})
		// The glue reports changes while the app listens; Go turns each into a State.
		s.Event("change", State{})
		s.Handle("change", func(c *module.Ctx, raw json.RawMessage) {
			var r reading
			if json.Unmarshal(raw, &r) == nil {
				c.Emit("change", state(r))
			}
		})
	},
}
```

The pieces of the API:

| Piece | What it does |
|---|---|
| `Name` | The module's name in JavaScript, an identifier: `nativeModule("battery")`. |
| `IOS.Class`, `Android.Class` | The glue classes: a Swift class in the package's `ios/` folder, a Java class (with its package) in `android/`. Leave one empty for a platform without glue; its `c.Native` calls then fail with `NotSupportedError`. |
| `s.Func(name, fn)` | Registers a function. `fn` may take a `*module.Ctx` first, then any number of parameters `encoding/json` can decode (numbers, strings, slices, maps, structs, pointers for values that may be `null`), and returns nothing, a value, an error, or a value and an error. JavaScript's arguments are decoded into the parameters in order; missing ones are zero values, extra ones a `TypeError`. A function runs on its own goroutine, so it may block on I/O or on the glue. A panic becomes an error, not a crash. |
| `c.Native(method, args...)`, `c.NativeInto(&out, method, args...)` | Call the glue's `method` on the main thread and wait for its answer. `c` is a `context.Context` that ends when the app does (or is reloaded in `tern native dev`). |
| `s.Event(name, example)` | Declares an event and the type of its value, for the TypeScript types. |
| `c.Emit(name, value)` | Sends an event to JavaScript's listeners; any goroutine may emit. It does nothing when nobody listens. |
| `s.Handle(event, fn)` | Handles an event the glue emits, in Go, so the logic stays in Go. Without a handler, the glue's events go to JavaScript as they are. |
| `s.OnListen(fn)` | Hears the first listener of an event arrive and the last one leave (`fn(c, event, on)`), for a module whose Go side watches something itself. The glue hears them too (`listen`). |
| `c.DataDir()` | A directory only the app reads, for files a module keeps. |
| `Permissions` | What the module asks the user for; see [Permissions and platform entries](#permissions-and-platform-entries). |

Function and event names are identifiers; `on` is reserved. A name used twice, a parameter `encoding/json` can't decode, or a `*module.Ctx` that isn't the first parameter is an error, and the build fails with the module's name.

### Errors

Return `module.Errorf("NotAllowedError", "…")` to reject the promise with that `name`. Any other error is a plain `Error`. Errors the glue answers with (`reply.fail(name, message)`) keep the name the glue gave.

```go
s.Func("connect", func(c *module.Ctx, id string) error {
	if id == "" {
		return module.Errorf("TypeError", "scanner.connect: give the scanner's id")
	}
	_, err := c.Native("connect", id)
	return err
})
```

```js
try {
  await scanner.connect(id);
} catch (e) {
  if (e.name === 'NotAllowedError') askAgainLater();
}
```

### 3. The Swift glue

A subclass of `TernModule` (from `mobile/ios/TernNative`) whose `call` answers the Go side's calls on the main thread, through a `TernReply`, once: `reply.value(json)` with a JSON-able value (dictionaries, arrays, strings, numbers, booleans, `nil`) or `reply.fail(name, message)`. A reply may come later, from a callback; it is dropped if the app was reloaded in the meantime.

```swift
import UIKit

// The battery module's iOS glue: UIDevice's battery monitoring. It reports
// the level and the state; Go makes the State.
final class BatteryModule: TernModule {
    private var observers: [NSObjectProtocol] = []

    override func call(_ method: String, _ args: [Any], _ reply: TernReply) {
        guard method == "read" else { return super.call(method, args, reply) } // NotSupportedError
        UIDevice.current.isBatteryMonitoringEnabled = true
        reply.value(reading())
        if observers.isEmpty { UIDevice.current.isBatteryMonitoringEnabled = false }
    }

    /// The first listener turns monitoring on, the last one off.
    override func listen(_ event: String, _ on: Bool) {
        guard event == "change" else { return }
        if on {
            UIDevice.current.isBatteryMonitoringEnabled = true
            let center = NotificationCenter.default
            for name in [UIDevice.batteryLevelDidChangeNotification, UIDevice.batteryStateDidChangeNotification] {
                observers.append(center.addObserver(forName: name, object: nil, queue: .main) { [weak self] _ in
                    guard let self else { return }
                    self.emit("change", self.reading()) // to Go's handler
                })
            }
        } else {
            reset()
        }
    }

    /// A reload in tern native dev: stop what the old app listened to.
    override func reset() {
        for o in observers { NotificationCenter.default.removeObserver(o) }
        observers.removeAll()
        UIDevice.current.isBatteryMonitoringEnabled = false
    }

    private func reading() -> [String: Any] {
        let d = UIDevice.current
        let status: String
        switch d.batteryState {
        case .charging: status = "charging"
        case .full: status = "full"
        case .unplugged: status = "unplugged"
        default: status = "unknown"
        }
        return ["level": Double(d.batteryLevel), "status": status]
    }
}
```

`host` is the `TernHostController`, for a module that presents a view controller. Glue objects are made when first used, one per app.

### 4. The Java glue

The same in Java: a public class with a constructor without arguments that extends `land.tern.host.TernModule`, whose `activity` and `host` fields are set before it is used. `call` runs on the main thread with the arguments as a `JSONArray`; `Reply.value` takes what `org.json` encodes (`JSONObject`, `JSONArray`, strings, numbers, booleans, `null`), `Reply.fail(name, message)` rejects. `reset` runs when `tern native dev` replaces the app, `stop` when the activity is destroyed.

```java
package land.tern.example;

import android.content.BroadcastReceiver;
import android.content.Context;
import android.content.Intent;
import android.content.IntentFilter;
import android.os.BatteryManager;

import org.json.JSONArray;
import org.json.JSONException;
import org.json.JSONObject;

import land.tern.host.TernModule;

public final class BatteryModule extends TernModule {
    private BroadcastReceiver receiver;

    @Override
    public void call(String method, JSONArray args, Reply reply) {
        if (!method.equals("read")) {
            super.call(method, args, reply); // NotSupportedError
            return;
        }
        // A sticky broadcast: registering without a receiver returns the last one.
        Intent last = activity.registerReceiver(null, new IntentFilter(Intent.ACTION_BATTERY_CHANGED));
        reply.value(reading(last));
    }

    @Override
    public void listen(String event, boolean on) {
        if (!event.equals("change")) return;
        if (on && receiver == null) {
            receiver = new BroadcastReceiver() {
                @Override
                public void onReceive(Context context, Intent intent) {
                    emit("change", reading(intent));
                }
            };
            activity.registerReceiver(receiver, new IntentFilter(Intent.ACTION_BATTERY_CHANGED));
        } else if (!on) {
            reset();
        }
    }

    @Override
    public void reset() {
        if (receiver != null) {
            activity.unregisterReceiver(receiver);
            receiver = null;
        }
    }

    @Override
    public void stop() {
        reset();
    }

    private static JSONObject reading(Intent in) {
        JSONObject o = new JSONObject();
        try {
            int level = in == null ? -1 : in.getIntExtra(BatteryManager.EXTRA_LEVEL, -1);
            int scale = in == null ? -1 : in.getIntExtra(BatteryManager.EXTRA_SCALE, -1);
            o.put("level", level >= 0 && scale > 0 ? (double) level / scale : -1);
            int s = in == null ? -1 : in.getIntExtra(BatteryManager.EXTRA_STATUS, -1);
            String status = "unknown";
            if (s == BatteryManager.BATTERY_STATUS_CHARGING) status = "charging";
            else if (s == BatteryManager.BATTERY_STATUS_FULL) status = "full";
            else if (s == BatteryManager.BATTERY_STATUS_DISCHARGING || s == BatteryManager.BATTERY_STATUS_NOT_CHARGING) status = "unplugged";
            o.put("status", status);
        } catch (JSONException ignored) {
        }
        return o;
    }
}
```

### 5. Register it

List the package's import path in tern.json:

```json
{ "mobile": { "modules": ["nativetodo/native/battery"] } }
```

`tern native build` then:

1. resolves the import paths with `go list` from the app's directory, so the modules' versions are the app's;
2. generates the gomobile package with the modules registered, and requires their Go modules in the generated Go module;
3. compiles each module's `ios/` Swift into the Xcode project and its `android/` Java into the APK;
4. describes the modules by running a small generated Go program, which runs each `Setup` (so a function that can't take JSON or a name used twice fails the build, naming the module) and writes the TypeScript types;
5. adds the modules' permissions, Info.plist entries and manifest entries, and names the glue classes in the Info.plist (`TernModules`) and the manifest (`land.tern.module.<name>` meta-data).

Two modules with the same `Name` are an error. Secure storage (below) is always registered, whether tern.json lists it or not.

`tern native dev` does the same for its [dev host](development.md): when it starts, it builds the dev host again if the modules or their Go, Swift or Java changed since the last build. Restart `tern native dev` after editing a module; edits to the app's Svelte code still reload in well under a second.

### 6. Test it

The Go side is ordinary Go. Test the logic directly:

```go
func TestState(t *testing.T) {
	if got := state(reading{Level: 0.15, Status: "unplugged"}); !got.Low || got.Percent != 15 {
		t.Fatalf("%+v", got)
	}
}
```

To call a registered module's functions as the app would, give `module.NewCtx` a fake `module.Host`, whose `Native` answers the glue's calls and whose `Emit` records events:

```go
package battery

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/Unfield/Tern/mobile/module"
)

// fakeHost answers the glue's calls and records events, in place of the app's runtime.
type fakeHost struct {
	level  float64
	status string
	events []string
}

func (h *fakeHost) Native(_ context.Context, mod, method string, args []any) (json.RawMessage, error) {
	if method != "read" {
		return nil, module.Errorf("NotSupportedError", "%s.%s", mod, method)
	}
	return json.Marshal(map[string]any{"level": h.level, "status": h.status})
}

func (h *fakeHost) Emit(mod, event string, value any) {
	b, _ := json.Marshal(value)
	h.events = append(h.events, event+" "+string(b))
}

func (h *fakeHost) DataDir() string { return "" }

func TestStateThroughTheModule(t *testing.T) {
	if err := module.Register(Module); err != nil {
		t.Fatal(err)
	}
	h := &fakeHost{level: 0.15, status: "unplugged"}
	c := module.NewCtx(context.Background(), "battery", h)

	out, err := module.Lookup("battery").Call(c, "state", nil)
	if err != nil {
		t.Fatal(err)
	}
	var s State
	if err := json.Unmarshal(out, &s); err != nil || !s.Low || s.Percent != 15 {
		t.Fatalf("state() = %s, %v", out, err)
	}

	// The glue's change event goes through Go's handler to JavaScript.
	module.Lookup("battery").Handle(c, "change", json.RawMessage(`{"level":0.9,"status":"charging"}`))
	if len(h.events) != 1 || h.events[0] != `change {"level":0.9,"percent":90,"charging":true,"status":"charging","low":false}` {
		t.Fatalf("events: %q", h.events)
	}
}
```

`Call` takes the arguments as a JSON array, as JavaScript sends them. `examples/native-todo/core/modules_test.go` goes further: it runs the app's module cards headless in both engines (the compiled bundle and QuickJS), with the glue faked in Go, and checks they make the same patches.

## Permissions and platform entries

A module declares what the user has to allow:

```go
var Module = &module.Module{
	Name: "scanner",
	Permissions: []module.Permission{{
		Name:    "bluetooth",
		Reason:  "Connects to your scanner.",
		IOS:     "NSBluetoothAlwaysUsageDescription",
		Android: []string{"android.permission.BLUETOOTH_CONNECT"},
	}},
	IOS: module.IOS{
		Class: "ScannerModule",
		Info:  map[string]any{"UIBackgroundModes": []string{"bluetooth-central"}},
	},
	Android: module.Android{
		Class:    "com.example.scanner.ScannerModule",
		Manifest: []string{`<uses-feature android:name="android.hardware.bluetooth_le" android:required="false" />`},
	},
	Setup: func(s *module.Setup) { /* … */ },
}
```

| Field | Meaning |
|---|---|
| `Permissions` | Each becomes a key of tern.json's `mobile.permissions`, next to the built-in `location`, `camera` and `notifications`: the app can replace the `Reason` or leave the permission out with `false` (see [Permissions](app-config.md#permissions)). `IOS` is the Info.plist key of the reason, `Android` the manifest permissions. |
| `IOS.Info` | Other Info.plist entries the module needs, as JSON values. |
| `IOS.PrivacyAPIs` | The required-reason APIs the glue uses, for the app's privacy manifest: a category such as `NSPrivacyAccessedAPICategoryDiskSpace` to its reason codes, such as `E174.1` (see [The privacy manifest](app-stores.md#the-privacy-manifest)). |
| `Android.Permissions` | Permissions declared always, such as normal ones granted at install. |
| `Android.Manifest`, `Android.Application` | XML elements for `<manifest>` and `<application>`, such as `<uses-feature>`, services or receivers. |

## Prebuilt libraries

A module's glue can call a library it doesn't compile: an `.xcframework` on iOS, an `.aar` or a `.jar` on Android, such as a Rust or C library with generated bindings. The module lists them in its manifest, with paths relative to its package's directory:

```go
var Module = &module.Module{
	Name: "fixture",
	IOS: module.IOS{
		Class: "FixtureModule",
		Frameworks: []module.Binary{
			// A static library with a module map, and the Swift bindings
			// generated beside it (relative to the .xcframework's folder).
			{Path: "binaries/TernFixtureFFI.xcframework", Swift: []string{"ternfixture.swift"}},
			// A dynamic framework: embedded in the app and signed.
			{Path: "binaries/TernFixtureKit.xcframework"},
		},
	},
	Android: module.Android{
		Class: "land.tern.example.fixture.FixtureModule",
		Libraries: []module.Binary{
			{Path: "binaries/ternfixture.aar"},
			{Path: "binaries/ternfixture-util.jar"},
		},
	},
	Setup: func(s *module.Setup) { /* … */ },
}
```

The glue then uses them as any Swift or Java code would: `import TernFixtureKit` (a framework's module) in Swift, and the `.aar`'s and the jar's classes in Java. `examples/native-modules` has this module, `native/fixture`, with the C and Java sources and the script that builds its libraries (`binaries/src/build.sh`), and host tests that call into them on both platforms.

An app can add libraries of its own, for its `ios.sources` and `android.sources`, in tern.json; a path alone is the short form:

```json
{
  "mobile": {
    "ios": { "frameworks": ["vendor/Crypto.xcframework", { "path": "vendor/CryptoFFI.xcframework", "swift": ["crypto.swift"] }] },
    "android": { "libraries": ["vendor/crypto.aar"] }
  }
}
```

The dev host (`tern native dev`) links the modules' libraries, not the app's, as it compiles the modules' glue but not the app's sources.

### Downloading a library

Instead of a path, a library can be a URL with its SHA-256, in the manifest (`URL`, `SHA256`) or in tern.json (`url`, `sha256`):

```go
{URL: "https://example.com/releases/1.4.0/Crypto.xcframework.zip", SHA256: "3f2a…", Swift: []string{"crypto.swift"}}
```

The build downloads it once into Tern's cache (`tern/native/binaries` in the user's cache directory, the one Firebase's libraries go to) and checks its SHA-256 every time; a file that doesn't match is an error and isn't used, and a cached file that no longer matches is downloaded again. On iOS the URL is a `.zip` with one `.xcframework` at its top level (and its Swift files, relative to the zip's top), as release pages ship them; on Android it is the `.aar` or `.jar` itself. Only `https` URLs are taken. `shasum -a 256 FILE` prints the hash.

### iOS

Every `.xcframework` is linked into the app. The build looks at its `Info.plist` and the slice it needs (the iPhone's `ios-arm64`, or the Simulator's `ios-arm64-simulator`, also within a combined `ios-arm64_x86_64-simulator`) before Xcode runs, and stops with an error that names what is missing:

- no slice for the platform or the architecture (a framework built only for the device, or only for an Intel Simulator);
- a static library whose headers have no `module.modulemap`, or a framework with neither `Modules/module.modulemap` nor a Swift module: Swift can't import it;
- a bare `.dylib` (Xcode embeds dynamic libraries only as frameworks).

A framework whose binary is a dynamic library is embedded in the app (its `Frameworks` folder) and signed with it; a static one is only linked. The Swift files listed with a framework, such as the bindings a generator like UniFFI writes beside the library, are compiled with the glue, so the glue calls their functions directly. They share one Swift module with the glue and Tern's own Swift, which names Apple's types with their module (`os.Logger`, `Foundation.Data`), so bindings may declare names such as `Logger` or `Data` themselves; the glue then has to write `Foundation.Data` for Apple's too. Two libraries with the same framework name are an error.

### Android

A `.jar`'s classes are compiled against and dexed into the app. An `.aar` brings:

- `classes.jar` and `libs/*.jar`: compiled against and dexed (with d8; not shrunk);
- `jni/<abi>/*.so`: native libraries for the ABIs the build makes (`arm64-v8a` by default, `-abi` for more), packed as `lib/<abi>/` in the APK and the App Bundle. An `.aar` without one of the build's ABIs is an error that says which it has;
- `res/`: resources, linked with the app's; an `R` class is generated for the library's package when its code reads one;
- `assets/`: merged into the app's assets (two libraries with the same asset are an error);
- `AndroidManifest.xml`: its `<uses-permission>`, `<permission>`, `<queries>` and `<uses-feature>` elements and its `<application>`'s children (activities, services, receivers, providers, `<meta-data>`) are merged into the app's manifest, with `${applicationId}` filled in. Elements of the same tag and name merge into one. The `<application>`'s own attributes and `<uses-sdk>` aren't taken.

Not supported: `.aar`s that need a newer `minSdkVersion` than the app's (an error), `proguard.txt` rules (the app isn't shrunk), manifest merge rules (`tools:` attributes) and class names relative to the library's package (`android:name=".Service"`: write them in full), data binding, Kotlin libraries that need the Kotlin standard library (add it as a `.jar`), and a Maven dependency tree: each library is listed on its own, its dependencies too.

## Sharing a module

A module in a Go module of its own works the same: publish the package with its `ios/` and `android/` folders, add it to the app with `go get`, and list its import path in `mobile.modules`. The build finds the glue in the package's directory in the module cache. Use a Java package of your own for the Android class, so two modules' classes can't collide.

## How a call travels

`battery.state()` calls the host function with the module, the function and the JSON arguments. Go runs the function on a goroutine and settles the promise at the next tick, as `fetch` does. `c.Native` queues a glue call that the next tick sends to the host as a device patch; the host hands it to the glue's `call`, and the reply comes back through `Bridge.Answer`, which wakes the waiting goroutine. Glue events come in through `Bridge.Emit`, to the module's Go handler if it has one, else to JavaScript. The same path runs in the compiled release bundle and in QuickJS in the dev host.

## Secure storage

`secureStorage` in `@ternkit/tern/device` keeps small secrets, such as tokens, in the platform's secure store. It is a native module itself ([`mobile/modules/securestorage`](../../mobile/modules/securestorage)), written like any other and included in every app:

```svelte
<script>
  import { secureStorage } from '@ternkit/tern/device';

  let token = $state(null);

  $effect(() => {
    secureStorage.get('token').then((t) => (token = t)); // string | null
    return secureStorage.on('change', ({ key, op }) => console.log(op, key)); // op: set, remove or clear
  });

  async function signIn(newToken) {
    await secureStorage.set('token', newToken);
    token = newToken;
  }
  async function signOut() {
    await secureStorage.remove('token');
    token = null;
  }
</script>
```

`keys()` lists the keys (in no particular order) and `clear()` removes them all. An item set with `{ biometrics: true }` asks for Face ID, Touch ID or a fingerprint when it is read: see [Secrets behind biometrics](device-apis.md#secrets-behind-biometrics).

| | iOS | Android |
|---|---|---|
| Store | The Keychain: generic passwords of the service `<bundle id>.tern.secure`, readable after the first unlock, on this device only (not restored to another phone from a backup) | The app's private preferences (`tern.secure`), each value encrypted with AES-256-GCM by a key in the Android Keystore, which never leaves it |
| After a reinstall | Kept (Keychain items outlive the app) | Gone |
| From a backup or a new phone | Not restored | Not readable: the preferences may be restored, but their key isn't, so the values are dropped |

**Why Android doesn't keep secrets across a reinstall.** The Keystore key that encrypts the values never leaves the phone and is deleted with the app; that is what keeps the values safe from a copy of the app's files. Android has no store like the Keychain that outlives the app without Play services (Block Store needs Google's library, which Tern's host doesn't use). Keeping the values across a reinstall would mean a key that leaves the Keystore, or backing up the values in a form a restore can read, and either makes them readable by whoever gets a backup. So Tern keeps the behaviour and drops what it can't read: on its first call in a run, the Android glue removes values the key can't open (ones a backup restored), so `keys()` lists only values `get` can read.

Design sign-in for both: after a reinstall on Android, and on a new phone on both platforms, `get` returns `null` and the app signs in again. On iOS the opposite can surprise: a token survives deleting the app. An app that wants a fresh start after a reinstall can keep a marker in `localStorage` (which a reinstall removes on both platforms) and clear secure storage when it is missing:

```js
if (!localStorage.getItem('installed')) {
  await secureStorage.clear();
  localStorage.setItem('installed', '1');
}
```

Go checks keys and values before the glue sees them, so both platforms take the same ones: a key is 1 to 256 characters without control characters (else `TypeError`), a value is UTF-8 text of at most 64 KB (else `QuotaExceededError`). A value the Keystore can no longer decrypt (its key was deleted) reads as `null` and is removed.

In a browser every call rejects with `NotSupportedError`: a page has nowhere to keep a secret its own scripts can't read, so a web app keeps secrets on its server, in a session. Simulator builds are signed ad hoc so that the Keychain works there.

Screenshots: `examples/native-todo/screenshots/modules-ios-device.png`, `modules-ios-dev.png` (the dev host) and `modules-android-device.png`.

## Limits

- The Android glue is Java source, compiled with `javac` against the platform's `android.jar`: no Kotlin, and no Gradle or Maven dependency resolution (or AndroidX unless added as libraries). The iOS project is generated by XcodeGen, so there is no way to add CocoaPods or Swift packages. A library comes as source in the module's folders or prebuilt (an `.xcframework`, `.aar` or `.jar`: see [Prebuilt libraries](#prebuilt-libraries)).
- Values cross between Go and the glue as JSON; there is no shared memory or binary channel.
- Changing a module needs a restart of `tern native dev`, which rebuilds the dev host.
