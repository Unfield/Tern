# CLI reference

Every `tern native` command and flag, as `go tool tern native <command> -h` prints them. Run them in the app's directory: they read its `tern.json`, `go.mod`, `node_modules` and `.env` there.

```
tern native <command> [options]
```

| Command | Does |
|---|---|
| [`dev`](#tern-native-dev) | Runs the app in the dev host on the Simulator, an iPhone, or an Android emulator or phone, and reloads it on every save. |
| [`build`](#tern-native-build) | Builds the app for the Simulator, iPhones, Android or (experimental) the Mac; with `-release`, a store build. |
| [`doctor`](#tern-native-doctor) | Checks the app against what the stores reject. |
| [`submit`](#tern-native-submit) | Uploads a store build to App Store Connect or Google Play. |
| [`keystore`](#tern-native-keystore) | Makes an Android upload keystore. |
| [`bundle`](#tern-native-bundle) | Compiles the native bundle to a Go package, for tests and headless runs. |
| [`test`](#tern-native-test) | Runs the app's host test scripts on the Simulator or an Android emulator or phone. |

Use `go tool tern`, which runs the Tern version the app's go.mod requires. `npx tern` runs an unrelated npm package.

**Exit codes.** 0 on success; 1 when the command fails (a build error, store checks with errors, a refused upload); 2 for a usage error, an unknown command, or `-h`. `tern native help` prints the command list and exits with 0.

## tern native dev

```bash
go tool tern native dev [flags]
```

Starts the dev server, builds the bundle with Vite in watch mode, builds the dev host if needed, installs and launches it, and reloads the app after every build. Stops with Ctrl-C. See [Development](development.md).

| Flag | Default | Meaning |
|---|---|---|
| `-sim name` | the booted iPhone Simulator | A Simulator's name or UDID; booted if it isn't. |
| `-device id` | | Run on this iPhone instead: devicectl's identifier or name. |
| `-team id` | `mobile.ios.team` | The team that signs the dev host for a device. |
| `-lan host` | the Mac's local network address | The address the iPhone reaches this Mac at. |
| `-android` | off | Run on an Android emulator or phone (adb) instead. |
| `-serial s` | the only device adb lists | With `-android`: the device's adb serial. |
| `-mac` | off | Run as a Mac app on this Mac instead (Mac Catalyst, experimental). See [Mac apps](macos.md#develop). |
| `-server url` | `mobile.server`, else `tern dev`'s address | The app's server, such as `http://127.0.0.1:5173`. |
| `-port n` | `8790` | The dev server's port. The dev host looks for it there when opened from the home screen. |
| `-host-id id` | `land.tern.devhost`, plus `.<team>` for a device | The dev host's bundle identifier. |
| `-rebuild-host` | off | Build the dev host again, even if it is up to date. |
| `-build-host` | off | Only build the dev host, then stop. |
| `-v` | off | Show the tools' output. |

## tern native build

```bash
go tool tern native build [flags]
```

Builds the app. Without flags: a Release `.app` for the Simulator. See [Release builds and signing](release-builds.md).

| Flag | Default | Meaning |
|---|---|---|
| `-device` | off | Build for iPhones, signed with `-team`: an `.app` and an `.ipa`. |
| `-team id` | `mobile.ios.team` | The Apple developer team that signs it. |
| `-android` | off | Build an Android APK (arm64 unless `-abi` says otherwise, signed with a debug key) instead. |
| `-mac` | off | Build a Mac app with Mac Catalyst (experimental), signed to run on this Mac unless `-sign` says otherwise. Not with `-device`, `-android` or `-release`. See [Mac apps](macos.md). |
| `-debug` | off | Build the Debug configuration. Not with `-release`. |
| `-o dir` | see below | Where the output goes. |
| `-release` | off | A store build: an `.xcarchive` and an exported `.ipa`, or with `-android` a signed `.aab` and `.apk`. |
| `-build-number n` | `mobile.build` | Replace `mobile.build` (and Android's `versionCode`), such as CI's run number. |
| `-abi list` | `arm64-v8a` | With `-android`: the ABIs, comma-separated: `arm64-v8a` and `x86_64` (the emulator on an Intel or AMD machine). |
| `-v` | off | Show the tools' output. |

iOS store builds (`-release`):

| Flag | Default | Meaning |
|---|---|---|
| `-method m` | `app-store-connect` | The export method: `app-store-connect`, `ad-hoc`, `development` or `enterprise`. |
| `-identity name` | | Sign manually with this codesigning identity (its name or SHA-1), with `-profile`. |
| `-profile p` | | The provisioning profile for manual signing: its UUID, name or `.mobileprovision` file. |
| `-extension-profile p` | | With `-profile`: the profile of the notification service extension (`BundleID.NotificationService`), which an app with `mobile.push` has: its UUID, name or file. |
| `-unsigned` | off | Archive without signing and don't export: a check that the app archives. |
| `-allow-provisioning-updates` | off | Let `xcodebuild` create and download certificates and profiles with the account in Xcode. |

Signed Mac builds (`-mac -sign`, see [Mac apps](macos.md#build-and-hand-out)):

| Flag | Default | Meaning |
|---|---|---|
| `-sign mode` | | `development` (Apple Development, for the team's Macs) or `developer-id` (Developer ID with the hardened runtime, for any Mac). Both are sandboxed. |
| `-identity name` | the keychain's only one | The certificate, by name or SHA-1, when the keychain has several of the kind. |
| `-team id` | the certificate's | The team, to pick a certificate. |
| `-allow-provisioning-updates` | off | With `-sign development`: sign automatically, letting `xcodebuild` create profiles, for push and associated domains. |
| `-notary-profile name` | | With `-sign developer-id`: notarize with this `notarytool` keychain profile, then staple. |

Android store builds (`-android -release`):

| Flag | Default | Meaning |
|---|---|---|
| `-keystore file` | `$TERN_ANDROID_KEYSTORE` | The upload keystore. |
| `-key-alias name` | `$TERN_ANDROID_KEY_ALIAS`, else `upload` | The key's alias. |

Output, unless `-o` says otherwise:

| Build | Output |
|---|---|
| Simulator | `dist/ios/iphonesimulator/<Name>.app` |
| `-device` | `dist/ios/iphoneos/<Name>.app` and `<Name>.ipa` |
| `-android` | `dist/android/<Name>.apk` |
| `-mac` | `dist/macos/<Name>.app`, with `-notary-profile` also `<Name>.zip` |
| `-release` | `dist/ios/release/<Name>.xcarchive` and `<Name>.ipa` |
| `-android -release` | `dist/android/release/<Name>.aab` and `<Name>.apk` |

`<Name>` is `mobile.name` with only its ASCII letters and digits. The generated projects are in `.tern/native/ios`, `.tern/native/macos` and `.tern/native/android`; keep `.tern/` and `dist/` in `.gitignore`.

## tern native doctor

```bash
go tool tern native doctor [flags]
```

Checks the app against what the stores reject, without building: identifiers, icons, permissions and usage descriptions, debug flags, plain HTTP, push environment, the privacy manifest, build numbers and signing. Exits with 1 when there are errors. See [App stores](app-stores.md#store-checks-tern-native-doctor).

| Flag | Default | Meaning |
|---|---|---|
| `-ios` | both stores | Check for the App Store only. |
| `-android` | both stores | Check for Google Play only. |
| `-mac` | off | Check the Mac app instead: its icon sizes, category, sandbox and certificates. |
| `-method m` | `app-store-connect` | The iOS export method the build will use. |

## tern native submit

```bash
go tool tern native submit [flags] [file.ipa | file.aab]
```

Uploads a store build: by default `dist/ios/release/<Name>.ipa` to App Store Connect, or with `-android` `dist/android/release/<Name>.aab` to Google Play. See [App stores](app-stores.md#submitting-tern-native-submit).

| Flag | Default | Meaning |
|---|---|---|
| `-android` | off | Upload an `.aab` to Google Play instead of an `.ipa` to App Store Connect. |
| `-track t` | `internal` | `-android`: the track, such as `internal`, `alpha`, `beta` or `production`. |
| `-status s` | `completed` | `-android`: the release's status: `completed`, or `draft` for an app Play hasn't published. |
| `-dry-run` | off | Check the file and the credentials and print what would be uploaded; upload nothing. |

## tern native keystore

```bash
TERN_ANDROID_KEYSTORE_PASSWORD=… go tool tern native keystore -o ~/keys/app-upload.p12 [flags]
```

Makes an Android upload keystore with the JDK's `keytool`: PKCS12, an RSA 4096 key valid for 30 years. The password comes from `TERN_ANDROID_KEYSTORE_PASSWORD` (the environment or the app's `.env`), at least 6 characters; Tern takes no password on the command line. It doesn't overwrite an existing file, and warns if the file is inside a git repository and not ignored. See [Release builds and signing](release-builds.md#make-the-upload-key).

| Flag | Default | Meaning |
|---|---|---|
| `-o file` | (required) | The keystore file to make, outside the repository. |
| `-key-alias name` | `upload` | The key's alias, as `tern native build -key-alias` and `TERN_ANDROID_KEY_ALIAS` name it. |
| `-dname dn` | `CN=<key alias>` | The certificate's name, such as `"CN=Jane Doe, O=Example"`. |

`-alias` is the deprecated name of `-key-alias`: it still works, with a warning, until Tern Native 1.0.

## tern native bundle

```bash
go tool tern native bundle -o dir
```

Builds the native bundle with Vite and compiles it to a Go package in `dir`, whose name is the package's: `bundle.go` (`New`), `css.go` (`CSS`), `app.css` and `app.js`. Constructs the compiler doesn't support are printed as warnings. For headless tests and benchmarks: see [Development](development.md#headless-runs-tern-native-bundle).

| Flag | Default | Meaning |
|---|---|---|
| `-o dir` | (required) | The Go package's directory. |

## tern native test

```bash
go tool tern native test [flags] [script.txt ...]
```

Builds the app as `tern native build` does, installs it fresh on the Simulator (or an Android emulator or phone, or runs it on this Mac) and runs each script, `tests/native/*.txt` unless files are named, through the host. See [Host tests](development.md#host-tests).

| Flag | Default | Meaning |
|---|---|---|
| `-sim name` | the booted iPhone | The Simulator's name or UDID; booted if it isn't. |
| `-android` | off | Run on an Android emulator or phone (adb) instead. |
| `-serial s` | the only device | With `-android`: the device's adb serial. |
| `-mac` | off | Run on this Mac instead (Mac Catalyst, experimental). |
| `-app path` | build one | A built `.app` or `.apk` to test. Not a store build: those run no scripts. |
| `-server url` | `mobile.server` | The app's server. On Android, a server on this machine's loopback is reached from the emulator at `10.0.2.2`, from a phone through `adb reverse`. |
| `-o dir` | `.tern/native/test` | Where each script's log and screenshot go. |
| `-timeout d` | `3m` | How long one script may take. |
| `-v` | off | Show the tools' output and the app's log. |

Exits with 1 when a script fails.

## Environment variables

Read from the environment, then from the app's `.env`:

| Variable | Used by | Meaning |
|---|---|---|
| `TERN_ANDROID_KEYSTORE` | `build -android -release` | The upload keystore file. |
| `TERN_ANDROID_KEY_ALIAS` | `build -android -release` | The key's alias. Default: `upload`. |
| `TERN_ANDROID_KEYSTORE_PASSWORD` | `build -android -release`, `keystore`, `doctor` | The keystore's password. |
| `TERN_ANDROID_KEY_PASSWORD` | `build -android -release` | The key's password, if not the keystore's. |
| `APP_STORE_CONNECT_ISSUER_ID` | `submit` | The App Store Connect API key's issuer. |
| `APP_STORE_CONNECT_KEY_ID` | `submit` | The API key's ID. |
| `APP_STORE_CONNECT_KEY` | `submit` | The `.p8` key's path or contents. |
| `GOOGLE_PLAY_SERVICE_ACCOUNT` | `submit -android` | The service account's JSON key: its path or contents. |

Read from the environment only, by the Android commands (`dev -android`, `build -android`, `keystore`):

| Variable | Meaning |
|---|---|
| `ANDROID_HOME`, `ANDROID_SDK_ROOT` | The Android SDK. Default: `~/Library/Android/sdk` or `~/Android/Sdk`. |
| `ANDROID_NDK_HOME` | The NDK. Default: the newest in the SDK's `ndk/`. |
| `JAVA_HOME` | The JDK (17 or newer). Default: what `/usr/libexec/java_home` names. |

## tern new -template native

```bash
go tool tern new -template native my-app      # or: npm create tern@latest my-app -- -template native
```

Creates an app for the web, iOS and Android: Tern pages with their data and form actions in Go, styled with Tern UI, a `mobile` section in tern.json with tabs, and `.tern/` and `dist/` in `.gitignore`. `tern new` without flags asks, and its third choice is this template. See [Getting started](getting-started.md).
