// Command fcmpin resolves the Firebase Cloud Messaging libraries that
// builds with mobile.android.fcm take, downloads them into the user's
// cache and writes their pins to internal/nativeapp/firebase.lock. Run it
// from the repository's root after changing nativeapp.FirebaseRoot:
//
//	go run ./internal/nativeapp/fcmpin
package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/Unfield/Tern/internal/nativeapp"
)

func main() {
	dir, err := nativeapp.FirebaseCacheDir()
	if err == nil {
		var lock string
		lock, err = nativeapp.PinFirebase(context.Background(), nativeapp.FirebaseHTTP(), dir)
		if err == nil {
			err = os.WriteFile(filepath.Join("internal", "nativeapp", "firebase.lock"), []byte(lock), 0o644)
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "fcmpin:", err)
		os.Exit(1)
	}
}
