# App stores

`tern native doctor` checks the app against what the App Store and Google Play reject, `tern native build -release` makes the signed store builds (see [Release builds and signing](release-builds.md)), and `tern native submit` uploads them to TestFlight or a Play track. All of it runs on your machine or CI runner with credentials you hold; [ADR 0035, milestone 5](../adr/0035-native-gestures-and-device-apis.md#milestone-5-release-builds-and-store-signing) records the design.

## The whole flow

```bash
go tool tern native doctor                    # both stores; -ios or -android for one
go tool tern native build -release            # dist/ios/release/Todos.ipa
go tool tern native submit -dry-run           # checks the .ipa and the API key, uploads nothing
go tool tern native submit                    # to App Store Connect; shows in TestFlight once processed

go tool tern native build -android -release   # dist/android/release/Todos.aab
go tool tern native submit -android           # to Google Play's internal track
```

## Store checks: tern native doctor

`tern native doctor` builds nothing. It resolves the native modules, generates the native files for each platform into `.tern/native/doctor` and checks them, the app's source in `src/`, and the signing setup. `tern native build -release` runs the same checks (without the signing ones, which it does itself) and stops at errors. Doctor exits with 1 when there are errors, and 0 otherwise.

```bash
go tool tern native doctor                 # both stores
go tool tern native doctor -ios -method ad-hoc
go tool tern native doctor -android
```

Each finding is printed as `level platform rule: message`, errors first:

```
✗ error ios icon: no app icon (mobile.icon): App Store Connect refuses an upload without one
! warning android signing: a release build needs the upload key: set TERN_ANDROID_KEYSTORE …
  info ios encryption: App Store Connect asks about encryption for each build; …
```

| Rule | Level | What it checks |
|---|---|---|
| `bundle-id` | error | No `mobile.bundleId`, or a `com.example.` bundle identifier or application ID. |
| `icon` | error (iOS), warning (Android) | No `mobile.icon`. |
| `icon` | error | A generated icon that isn't its size in pixels, among them the dark and tinted iOS icons and Android's themed icon when `mobile.icon` has them; an iOS icon that isn't opaque (the dark and tinted ones may be transparent). |
| `permissions` | error | The app's source uses an API (`navigator.geolocation`, `<input capture>` or `getUserMedia`, `Notification`, `pushManager.subscribe`, `notifications.schedule`) whose permission `mobile.permissions` turns off; an iOS permission without a reason; an empty `NS…UsageDescription` in `mobile.ios.info`. |
| `permissions` | warning | `location` or `camera` turned off while Tern's iOS host links the API (App Store Connect may answer with ITMS-90683). |
| `permissions` | info | A permission with the default reason, which App Review may find too vague. |
| `debug` | error | `android:debuggable` or `android:testOnly` in the manifest; the dev host's `TernDevURL` in the Info.plist or manifest. |
| `ats` | warning | `mobile.server` is plain HTTP; `NSAllowsArbitraryLoads` in `mobile.ios.info`. |
| `server` | error | A page needs the app's server (a `Load`, actions, a layout load or a restricting Access rule) and `mobile.server` is empty. See [The app's server](app-config.md#the-apps-server). |
| `push` | error | `mobile.push` uses APNs' development environment for an App Store, ad hoc or enterprise build. |
| `privacy` | error | The app's Swift (`ios.sources`) or a module's Swift glue uses a required-reason API the privacy manifest doesn't declare (ITMS-91053). |
| `privacy` | warning | `mobile.ios.privacy.tracking` is true without `trackingDomains`. |
| `version` | warning | The build number isn't higher than the last store build's in `dist/ios/release` (the archive's `CFBundleVersion`, same version) or `dist/android/release` (the bundle's `versionCode`). |
| `encryption` | info | `ITSAppUsesNonExemptEncryption` isn't set in `mobile.ios.info`; an app that only uses HTTPS is exempt (`false`). |
| `signing` | warning | No certificate of the method's kind for the team in the keychain (iOS, on a Mac); the upload key's settings missing (Android). |

`-method` tells the iOS checks which export method the build will use (default `app-store-connect`); it decides the push check and which certificate the signing check looks for.

A typical first run on a new app reports the `com.example` identifier, the missing icon, the default permission reasons and the encryption question. Fix them in tern.json:

```json
{
  "mobile": {
    "bundleId": "com.yourdomain.todos",
    "icon": "assets/icon.png",
    "permissions": { "location": "Shows the shops near you." },
    "ios": { "info": { "ITSAppUsesNonExemptEncryption": false } }
  }
}
```

## The privacy manifest

Every iOS build has a `PrivacyInfo.xcprivacy`: Apple rejects uploads that use a "required reason" API without declaring it. Tern declares what its host and Go's runtime use:

| Category | Reason | Why |
|---|---|---|
| `NSPrivacyAccessedAPICategoryUserDefaults` | `CA92.1` | The host's launch arguments, the push subscription and pending notification taps. |
| `NSPrivacyAccessedAPICategoryFileTimestamp` | `C617.1` | `File.lastModified` of picked files, copied into the app's cache; Go's `os.Stat` on the app's own files (`localStorage`, cookies). |
| `NSPrivacyAccessedAPICategorySystemBootTime` | `35F9.1` | Go's runtime measures time with `mach_absolute_time`. |

A native module adds its own (`module.IOS.PrivacyAPIs`, a category to its reasons), and the app adds its own and what it collects and tracks in `mobile.ios.privacy`:

```json
{
  "mobile": {
    "ios": {
      "privacy": {
        "accessedAPIs": { "NSPrivacyAccessedAPICategoryDiskSpace": ["E174.1"] },
        "collectedDataTypes": [
          {
            "NSPrivacyCollectedDataType": "NSPrivacyCollectedDataTypeEmailAddress",
            "NSPrivacyCollectedDataTypeLinked": true,
            "NSPrivacyCollectedDataTypeTracking": false,
            "NSPrivacyCollectedDataTypePurposes": ["NSPrivacyCollectedDataTypePurposeAppFunctionality"]
          }
        ],
        "tracking": false,
        "trackingDomains": []
      }
    }
  }
}
```

Categories must look like `NSPrivacyAccessedAPICategory…` and reasons like `E174.1`; the build names the key of a value that doesn't. The `privacy` check scans `.swift` and `.m` files of `ios.sources` and the modules' glue for user defaults, file timestamps, boot time, disk space and active keyboards APIs, and fails when one isn't declared.

## Submitting: tern native submit

`tern native submit` uploads `dist/ios/release/<Name>.ipa` (or with `-android`, `dist/android/release/<Name>.aab`); a path as its argument uploads another file. Credentials come from the environment, then the app's `.env`. `-dry-run` does everything up to the first request to Apple or Google: it checks the file and the credentials and prints what it would upload, where, and the file's SHA-256.

### App Store Connect

Once:

1. Create the app's record in App Store Connect (Apps, +, New App) with the bundle identifier. `submit` looks the app up and stops if it isn't there.
2. Make an API key (Users and Access, Integrations, App Store Connect API) with the App Manager or Developer role, and download the `.p8` file.
3. Set:

| Variable | Meaning |
|---|---|
| `APP_STORE_CONNECT_ISSUER_ID` | The issuer ID shown above the keys. |
| `APP_STORE_CONNECT_KEY_ID` | The key's ID. |
| `APP_STORE_CONNECT_KEY` | The `.p8` file's path, or its contents (for CI secrets). |

`tern native submit` checks the `.ipa` (its bundle identifier is `mobile.bundleId`, and it is signed with a provisioning profile that lists no devices, so not a development or ad hoc build) and the key (an ES256 token that it signs and verifies). Then it looks the app up in App Store Connect's API and uploads with `xcrun altool --upload-package` and the key. A key given as contents goes into a private temporary file for the upload and is removed afterwards. The build shows in TestFlight once App Store Connect has processed it; submitting it for review is done in App Store Connect.

### Google Play

Once:

1. Create the app in Play Console. Play takes the first bundle of a new app only through Play Console, so upload the first `.aab` by hand.
2. In Google Cloud, make a service account with the Google Play Android Developer API enabled, and create a JSON key for it.
3. Invite the service account's email in Play Console (Users and permissions) with permission to release.
4. Set `GOOGLE_PLAY_SERVICE_ACCOUNT` to the key file's path or its contents.

After that:

```bash
go tool tern native submit -android                   # the internal track, completed
go tool tern native submit -android -track beta
go tool tern native submit -android -status draft     # for an app Play hasn't published yet
```

It checks the bundle (its layout, the package against `mobile.bundleId` or `mobile.android.applicationId`, signed, not debuggable) and the service account's key, signs a JWT (RS256, with the standard library) for an access token, and runs one edit of the Android Publisher API: insert, upload the bundle, set the track's release to the bundle's `versionCode`, commit. If a step fails, it deletes the edit and says which step failed and what Google answered.

## In CI

```yaml
# Android, on a runner with the Android SDK, NDK and a JDK 17
- run: echo "$UPLOAD_KEYSTORE_BASE64" | base64 -d > "$RUNNER_TEMP/upload.p12"
  env:
    UPLOAD_KEYSTORE_BASE64: ${{ secrets.UPLOAD_KEYSTORE_BASE64 }}
- run: go tool tern native build -android -release -build-number ${{ github.run_number }}
  env:
    TERN_ANDROID_KEYSTORE: ${{ runner.temp }}/upload.p12
    TERN_ANDROID_KEYSTORE_PASSWORD: ${{ secrets.UPLOAD_KEYSTORE_PASSWORD }}
- run: go tool tern native submit -android
  env:
    GOOGLE_PLAY_SERVICE_ACCOUNT: ${{ secrets.GOOGLE_PLAY_SERVICE_ACCOUNT }}

# iOS, on a macOS runner with Xcode and XcodeGen; the certificate and profile installed first
- run: go tool tern native build -release -identity "Apple Distribution: Example (ABCDE12345)" -profile ci/Todos_App_Store.mobileprovision -build-number ${{ github.run_number }}
- run: go tool tern native submit
  env:
    APP_STORE_CONNECT_ISSUER_ID: ${{ secrets.ASC_ISSUER_ID }}
    APP_STORE_CONNECT_KEY_ID: ${{ secrets.ASC_KEY_ID }}
    APP_STORE_CONNECT_KEY: ${{ secrets.ASC_KEY }}
```

On a CI Mac, import the distribution certificate (a `.p12` exported from Keychain Access) into a temporary keychain with `security import` before the build; manual signing with a profile file is the predictable choice there. Without certificates, `tern native build -release -unsigned` still checks that the app archives. `tern native doctor` exits with 1 on errors, so it can gate a pipeline.

## Compared with EAS

What Tern does: store builds on your machine or CI, signing with certificates, profiles and keys you hold, the store checks before the build, the privacy manifest, uploads to TestFlight and a Play track, and dry runs.

What it doesn't, and Expo's EAS does: build servers (a Mac in the cloud for iOS), creating and storing certificates, profiles and keystores for you, over-the-air updates, store metadata and screenshots, submitting for review, promoting between tracks, and Android minification. Tern never stores credentials, and it talks to Apple's and Google's services only in `submit`, and through `xcodebuild` in device builds and with `-allow-provisioning-updates` (see [Release builds and signing](release-builds.md#automatic-signing)).
