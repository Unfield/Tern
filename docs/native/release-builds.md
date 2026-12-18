# Release builds and signing

`tern native build` compiles the app's Svelte code to Go and builds a native app with no JavaScript engine in it: an `.app` for the Simulator, an `.app` and `.ipa` for iPhones, or an APK for Android. With `-release` it makes what the stores take, signed with your certificates and keys. Everything runs on your machine or your CI runner; there is no build service.

## Quick reference

```bash
go tool tern native build                            # Simulator: dist/ios/iphonesimulator/Todos.app
go tool tern native build -device -team ABCDE12345   # iPhones: dist/ios/iphoneos/Todos.app and Todos.ipa
go tool tern native build -android                   # Android: dist/android/Todos.apk, debug-signed
go tool tern native build -release                   # App Store: dist/ios/release/Todos.xcarchive and Todos.ipa
go tool tern native build -android -release          # Google Play: dist/android/release/Todos.aab and Todos.apk
```

The file names come from `mobile.name` with everything but ASCII letters and digits dropped (`My Todos` becomes `MyTodos`). `-o dir` puts the output elsewhere. A build needs `mobile.bundleId` in tern.json. All flags are in the [CLI reference](cli.md#tern-native-build).

## What a build does

The steps print with their times. For iOS, in `.tern/native/ios`:

1. **Resolve Tern**: the copy of Tern the app's go.mod requires.
2. **Bundle**: Vite builds the app's native bundle, and Tern's JS→Go compiler turns it into a Go package (`bundle`). Svelte's runtime, reactivity and the app's code run as Go code. Constructs the compiler doesn't support are listed; running one throws an `InternalError`, which the [device log](development.md#the-devices-log) shows.
3. **Native modules**: resolve the packages in `mobile.modules` with `go list`, and check each module's `Setup` (see [Native modules](modules.md)).
4. **Generate** the Go module (`ternnativeapp`, with Tern replaced by the app's copy), the gomobile package `ternnative`, the Info.plist, the asset catalog with the icons and launch screen, the privacy manifest, and an XcodeGen `project.yml` with the Swift host, the app entry, the modules' Swift and `ios.sources`. Nothing is added to the app's own go.mod.
5. **gomobile bind** builds `Ternnative.xcframework`: `ios/arm64` for a device, this Mac's architecture for the Simulator. If Xcode's path has a space in it, which gomobile can't handle, the build goes through an `xcrun` that names Xcode by a link without one.
6. **XcodeGen and xcodebuild** build the app, Release unless you pass `-debug`.

For Android, in `.tern/native/android`, steps 1 to 3 are the same; then:

4. **Generate** the Go module, the gomobile package, `AndroidManifest.xml` and the resources (icons, launch theme).
5. **gomobile bind** with `-target android/arm64` builds `ternnative.aar`. The native library is linked for 16 KB memory pages.
6. **javac** compiles the Java host, the modules' Java and `android.sources`; **d8** makes the dex (min API 30); **aapt2** links the APK against platform 36; **zipalign** and **apksigner** finish it.

There is no Gradle: the build uses the SDK's tools directly. A Gradle build would download Gradle, the Android Gradle plugin and their dependencies on first use and needs a project tree per app; the direct build needs nothing beyond the SDK.

## iOS: Simulator and devices

```bash
go tool tern native build
xcrun simctl install booted dist/ios/iphonesimulator/Todos.app
xcrun simctl launch booted com.example.todos
```

A Simulator build is signed ad hoc, which needs no team and gives the app the entitlement the Keychain needs (for [secure storage](modules.md#secure-storage)).

```bash
go tool tern native build -device -team ABCDE12345
xcrun devicectl device install app --device <id> dist/ios/iphoneos/Todos.app
```

A device build is signed automatically with your team (`-team`, else `mobile.ios.team`) and a development profile; this build passes `-allowProvisioningUpdates`, so Xcode may create the profile with the account signed in to Xcode. The `.ipa` next to the `.app` is the app zipped in `Payload/`, for ad hoc and development installs. For TestFlight and the App Store, use `-release`.

An app on an `http://` server gets `NSAllowsLocalNetworking`, so it reaches a server on the local network; use `https` for anything else.

## iOS: store builds

`tern native build -release` archives the app and exports an `.ipa`:

- `xcodebuild archive`: Release, for devices, no bitcode, dSYMs kept, into `dist/ios/release/<Name>.xcarchive`.
- A check that the archived binary contains no dev host code (QuickJS, `mobile/dev`); a build that does fails.
- `xcodebuild -exportArchive` with a generated `ExportOptions.plist`: the method, the team, the signing style, `uploadSymbols` on (for App Store Connect's crash reports), and the build number as tern.json has it (`manageAppVersionAndBuildNumber` off). The `.ipa` goes to `dist/ios/release/<Name>.ipa`.

The [store checks](app-stores.md#store-checks-tern-native-doctor) run before anything is compiled, and the build stops at errors. The entitlements come from tern.json (`aps-environment` for `mobile.push`), and every build has a [privacy manifest](app-stores.md#the-privacy-manifest).

### Export methods

`-method` is the export method:

| `-method` | For | Signs with | Profile |
|---|---|---|---|
| `app-store-connect` (default) | TestFlight and the App Store | Apple Distribution | App Store |
| `ad-hoc` | Installs on registered devices | Apple Distribution | Ad Hoc |
| `development` | Installs on registered devices, debuggable | Apple Development | Development |
| `enterprise` | In-house distribution (Enterprise Program) | Distribution | In House |

### What you need once

1. A membership in the Apple Developer Program, and the team's ID (Membership details), in `mobile.ios.team` or `-team`.
2. An App ID for `mobile.bundleId`, with Push Notifications turned on if the app uses `mobile.push`. An app with `mobile.push` also has a notification service extension, which needs an App ID of its own: `<bundle ID>.NotificationService` (see [The service extension](notifications.md#the-service-extension)).
3. Certificates with their private keys in the login keychain: an Apple Distribution certificate for the store, ad hoc and enterprise methods, and for automatic signing also an Apple Development certificate (the archive is signed for development, the export for distribution). Make them in Xcode (Settings, Accounts, Manage Certificates) or at developer.apple.com.
4. Provisioning profiles for the App ID on this Mac: for automatic signing a development profile and one of the method's kind; for manual signing the one you name. With the service extension, the same again for its App ID.

### Automatic signing

```bash
go tool tern native build -release -team ABCDE12345
```

Xcode picks the certificate and profiles on this Mac. Tern doesn't let a store build talk to Apple's developer services unless you pass `-allow-provisioning-updates`, which lets `xcodebuild` create and download certificates and profiles with the account signed in to Xcode. Without it, Tern checks first that the keychain and this Mac have what automatic signing needs.

### Manual signing

```bash
go tool tern native build -release \
  -identity "Apple Distribution: Jane Doe (ABCDE12345)" \
  -profile ~/Downloads/Todos_App_Store.mobileprovision
```

`-identity` is the codesigning identity's name, as `security find-identity -v -p codesigning` lists it, or its SHA-1. `-profile` is a profile's UUID, its name, or a `.mobileprovision` file, which Tern copies to `~/Library/Developer/Xcode/UserData/Provisioning Profiles` where Xcode looks for it. Give both or neither. Use a profile you made at developer.apple.com: Xcode refuses its own managed profiles for manual signing. Manual signing with a profile file is the predictable choice on CI.

An app with the notification service extension needs a second profile, for `<bundle ID>.NotificationService`: pass it with `-extension-profile`, in the same forms as `-profile`.

### The signing checks

Before compiling anything, Tern reads the keychain (`security find-identity -v -p codesigning`, with each certificate's team and expiry) and the profiles on this Mac, and stops with what is missing and what is there:

```
error no distribution certificate of team ABCDE12345 in the keychain, which automatic signing for app-store-connect needs. Create one in Xcode (Settings › Accounts › Manage Certificates) or at developer.apple.com, and install it with its private key.
      The keychain has:
        Apple Development: Jane Doe (QWERTY1234) (team ABCDE12345)
```

For manual signing it checks that the identity exists, is of the method's kind (distribution or development) and hasn't expired, and that the profile is for the bundle identifier, of the method's kind, not expired, includes the identity's certificate, belongs to the same team, and has the push entitlement if the app uses `mobile.push`. The extension's profile gets the same checks for its bundle identifier, without the push entitlement.

### Unsigned archives

`-unsigned` archives without signing and doesn't export: a check that the app archives, for CI without certificates. The dev code check still runs.

## Android: APKs

```bash
go tool tern native build -android
adb install -r dist/android/Todos.apk
```

The APK is for arm64 (current phones and emulators on Apple silicon; `-abi x86_64` adds or picks the x86_64 emulators of Intel and AMD machines), with minSdk 30 (Android 11) and targetSdk 36. It is signed with a debug key that Tern makes once with `keytool`, in the user cache: `~/Library/Caches/tern/native/android/debug.keystore` on macOS.

The application ID is `mobile.bundleId` with `-` as `_` (Android doesn't allow `-`), or `mobile.android.applicationId`. An app on an `http://` server gets `usesCleartextTraffic`.

What the build needs:

- The Android SDK (`ANDROID_HOME`, else `ANDROID_SDK_ROOT`, else Android Studio's default place: `~/Library/Android/sdk` or `~/Android/Sdk`) with a platform of API 36 or newer, build tools, platform tools and an NDK (`ANDROID_NDK_HOME`, else the newest in the SDK). Tern takes the newest of each.
- A JDK 17 or newer (`JAVA_HOME`, else the one `/usr/libexec/java_home` names). Android Studio's works.

## Android: store builds

Google Play signs the APKs it delivers with the app's signing key, which Play keeps (Play App Signing). You sign what you upload with your **upload key**.

### Make the upload key

```bash
export TERN_ANDROID_KEYSTORE_PASSWORD='a long password'
go tool tern native keystore -o ~/keys/todos-upload.p12 -dname "CN=Jane Doe, O=Example"
```

It is a PKCS12 keystore with an RSA 4096 key, valid for 30 years, made with the JDK's `keytool`. The alias is `upload` (`-key-alias` for another), the password at least 6 characters, and Tern doesn't overwrite an existing file. It warns when the keystore lands inside a git repository without being ignored.

**Back up the keystore and its password now**, somewhere other than this machine (a password manager, an encrypted backup). If it is lost, Play's support has to reset the upload key before the app can be updated again.

### Point the build at it

Builds read the key's settings from the environment, then from the app's `.env` (which `.gitignore` should list):

| Variable | Meaning |
|---|---|
| `TERN_ANDROID_KEYSTORE` | The keystore file (PKCS12 or JKS), or `-keystore`. |
| `TERN_ANDROID_KEY_ALIAS` | The key's alias, or `-key-alias`. Default: `upload`. |
| `TERN_ANDROID_KEYSTORE_PASSWORD` | The keystore's password. |
| `TERN_ANDROID_KEY_PASSWORD` | The key's password, if not the same (PKCS12 keystores have one). |

The passwords are `settings.Secret`s: they never show in output or errors, never go in tern.json, and reach `keytool`, `apksigner` and `jarsigner` through their environment, not their command line. Before the build, `keytool -list` checks that the keystore opens, that it has the alias, and that the key isn't a debug key (`CN=Android Debug`), which Play refuses.

### Build

```bash
go tool tern native build -android -release
```

It makes, in `dist/android/release`:

- **`Todos.aab`**, the App Bundle for Play. aapt2 links the manifest and resources in protobuf format, and Tern assembles the bundle in Go: `base/manifest/AndroidManifest.xml`, `base/dex/classes.dex`, `base/res/`, `base/resources.pb`, `base/lib/arm64-v8a/libgojni.so`, `base/native.pb` and `BundleConfig.pb`. No bundletool and no Gradle run here; Play runs bundletool on its side. `jarsigner` signs it with SHA-256 and RSA, as Play wants.
- **`Todos.apk`**, the same app as an APK signed with the upload key (apksigner, v2 and v3 signatures): to install with `adb install` or hand out yourself.

The build checks that the native library is aligned for 16 KB pages, which Play requires of apps for Android 15 and later, and that it contains no dev host code. Only arm64 is built; R8 and minification are not done.

## Version and build number

| tern.json | iOS | Android |
|---|---|---|
| `mobile.version` (default `1.0`) | `CFBundleShortVersionString` | `versionName` |
| `mobile.build` (default `1`) | `CFBundleVersion` | `versionCode`, unless `mobile.android.versionCode` is set |

Both stores take each build number once, so raise `mobile.build` for every upload, or pass `-build-number` (CI's run number, for example), which replaces `mobile.build` and, when it is a whole number, Android's `versionCode` for that build. [`tern native doctor`](app-stores.md#store-checks-tern-native-doctor) warns when the number isn't higher than the last store build in `dist/*/release`.

## Limits

- Android builds are arm64 only; no x86_64 or 32-bit ABIs.
- No R8 or minification on Android.
- Incremental builds compile the whole bundle's Go package and run `gomobile bind` again: changing one string takes about as long as a small Go build (see [Performance](performance.md)). Use [`tern native dev`](development.md) while you work.
- iOS builds need a Mac with Xcode and XcodeGen; Android builds need the SDK, NDK and a JDK.
