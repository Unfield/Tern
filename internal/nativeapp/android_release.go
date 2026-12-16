package nativeapp

import (
	"bytes"
	"debug/elf"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/Unfield/Tern/settings"
)

// Android store builds (tern native build -android -release): a signed
// App Bundle for Google Play and a signed APK, both with the app's upload
// key. Its keystore, alias and passwords come from the environment (or
// the app's .env), never from tern.json, and the passwords reach keytool,
// apksigner and jarsigner through their environment, never their
// command line, so they show in no process list or log.

// AndroidSigning is the upload key: settings from the environment.
type AndroidSigning struct {
	// Keystore is the keystore file (PKCS12 or JKS).
	Keystore string `env:"TERN_ANDROID_KEYSTORE"`
	// Alias is the key's alias in it. Default: upload.
	Alias string `env:"TERN_ANDROID_KEY_ALIAS" default:"upload"`
	// StorePassword is the keystore's password; KeyPassword the key's,
	// if not the same (PKCS12 keystores have one password).
	StorePassword settings.Secret `env:"TERN_ANDROID_KEYSTORE_PASSWORD"`
	KeyPassword   settings.Secret `env:"TERN_ANDROID_KEY_PASSWORD"`
}

// The environment variables the signing tools read the passwords from.
const (
	envStorePass = "TERN_SIGN_STOREPASS"
	envKeyPass   = "TERN_SIGN_KEYPASS"
)

// LoadAndroidSigning reads the upload key's settings with lookup (the
// environment, then the app's .env); keystore and alias, from flags,
// override them.
func LoadAndroidSigning(lookup func(string) (string, bool), keystore, alias string) (AndroidSigning, error) {
	var s AndroidSigning
	if err := settings.LoadFrom(&s, lookup); err != nil {
		return s, err
	}
	if keystore != "" {
		s.Keystore = keystore
	}
	if alias != "" {
		s.Alias = alias
	}
	if s.Keystore == "" {
		return s, errors.New("a release build needs the upload key: set TERN_ANDROID_KEYSTORE to the keystore (or pass -keystore), " +
			"TERN_ANDROID_KEY_ALIAS and TERN_ANDROID_KEYSTORE_PASSWORD; make a keystore with tern native keystore")
	}
	if !isFile(s.Keystore) {
		return s, fmt.Errorf("the keystore %s doesn't exist", s.Keystore)
	}
	if s.StorePassword == "" {
		return s, errors.New("TERN_ANDROID_KEYSTORE_PASSWORD isn't set: the keystore's password (in the environment or the app's .env, never tern.json)")
	}
	if s.KeyPassword == "" {
		s.KeyPassword = s.StorePassword
	}
	return s, nil
}

// env is the tools' environment with the passwords.
func (s AndroidSigning) env(base []string) []string {
	return append(base, envStorePass+"="+s.StorePassword.Reveal(), envKeyPass+"="+s.KeyPassword.Reveal())
}

// CheckKeystore checks that the keystore opens with the password and
// has the alias, before the build: keytool -list.
func (t *Tools) CheckKeystore(sdk *AndroidSDK, s AndroidSigning) error {
	// In English, whatever the Mac's language, for the messages below.
	cmd := exec.Command(filepath.Join(sdk.JavaHome, "bin", "keytool"), "-J-Duser.language=en", "-list", "-keystore", s.Keystore,
		"-alias", s.Alias, "-storepass:env", envStorePass)
	cmd.Env = s.env(sdk.env())
	out, err := cmd.CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(out))
		switch {
		case strings.Contains(msg, "password was incorrect"), strings.Contains(msg, "Keystore was tampered"):
			return fmt.Errorf("the keystore %s doesn't open with TERN_ANDROID_KEYSTORE_PASSWORD", s.Keystore)
		case strings.Contains(msg, "does not exist"), strings.Contains(msg, "<"+s.Alias+">"):
			return fmt.Errorf("the keystore %s has no key %q (TERN_ANDROID_KEY_ALIAS); keytool -list -keystore %s lists its aliases", s.Keystore, s.Alias, s.Keystore)
		}
		return fmt.Errorf("keytool -list %s: %s", s.Keystore, msg)
	}
	if bytes.Contains(out, []byte("Android Debug")) {
		return errors.New("the keystore's key is a debug key (CN=Android Debug), which Google Play refuses")
	}
	return nil
}

// signAPK signs an aligned APK with the upload key (apksigner: v2 and v3
// signatures, for Android 11 and newer).
func (t *Tools) signAPK(sdk *AndroidSDK, s AndroidSigning, in, out string) error {
	return t.runEnv(s.env(sdk.env()), filepath.Dir(in), sdk.Tool("apksigner"), "sign", "--v4-signing-enabled", "false", "--ks", s.Keystore,
		"--ks-key-alias", s.Alias, "--ks-pass", "env:"+envStorePass, "--key-pass", "env:"+envKeyPass, "--out", out, in)
}

// signAAB signs a bundle with the upload key, as Play wants it: a JAR
// signature (jarsigner, SHA-256).
func (t *Tools) signAAB(sdk *AndroidSDK, s AndroidSigning, aab string) error {
	return t.runEnv(s.env(sdk.env()), filepath.Dir(aab), filepath.Join(sdk.JavaHome, "bin", "jarsigner"),
		"-keystore", s.Keystore, "-storepass:env", envStorePass, "-keypass:env", envKeyPass,
		"-sigalg", "SHA256withRSA", "-digestalg", "SHA-256", aab, s.Alias)
}

// KeystoreOptions configure GenerateKeystore.
type KeystoreOptions struct {
	// Path is the keystore to make; it must not exist.
	Path string
	// Alias is the key's alias. Default: upload.
	Alias string
	// DName is the certificate's distinguished name, such as
	// "CN=Jane Doe, O=Example". Default: CN=<alias>.
	DName string
	// Password is the keystore's password (at least 6 characters).
	Password settings.Secret
}

// GenerateKeystore makes an upload keystore with keytool: PKCS12, an RSA
// 4096 key valid for 30 years (Play wants keys valid past 2033).
func GenerateKeystore(sdk *AndroidSDK, o KeystoreOptions) error {
	if o.Alias == "" {
		o.Alias = "upload"
	}
	if o.DName == "" {
		o.DName = "CN=" + o.Alias
	}
	if len(o.Password.Reveal()) < 6 {
		return errors.New("the keystore's password (TERN_ANDROID_KEYSTORE_PASSWORD) must have at least 6 characters")
	}
	if _, err := os.Stat(o.Path); err == nil {
		return fmt.Errorf("%s exists; Tern doesn't overwrite a keystore", o.Path)
	}
	if err := os.MkdirAll(filepath.Dir(o.Path), 0o700); err != nil {
		return err
	}
	s := AndroidSigning{StorePassword: o.Password, KeyPassword: o.Password}
	cmd := exec.Command(filepath.Join(sdk.JavaHome, "bin", "keytool"), "-genkeypair", "-keystore", o.Path,
		"-storetype", "PKCS12", "-alias", o.Alias, "-keyalg", "RSA", "-keysize", "4096", "-validity", "10950",
		"-dname", o.DName, "-storepass:env", envStorePass, "-keypass:env", envKeyPass)
	cmd.Env = s.env(sdk.env())
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("keytool -genkeypair: %w: %s", err, out)
	}
	return os.Chmod(o.Path, 0o600)
}

// GitIgnored reports whether git ignores path (false outside a repo).
func GitIgnored(path string) (inRepo, ignored bool) {
	dir := filepath.Dir(path)
	if exec.Command("git", "-C", dir, "rev-parse", "--is-inside-work-tree").Run() != nil {
		return false, false
	}
	return true, exec.Command("git", "-C", dir, "check-ignore", "-q", path).Run() == nil
}

// CheckPageSize checks that a native library's segments are aligned to
// 16 KB pages, which Google Play requires of apps for Android 15 and
// newer.
func CheckPageSize(lib string) error {
	f, err := elf.Open(lib)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	for _, p := range f.Progs {
		if p.Type == elf.PT_LOAD && p.Align < 16384 {
			return fmt.Errorf("%s: a LOAD segment is aligned to %d bytes; Google Play needs 16 KB pages", filepath.Base(lib), p.Align)
		}
	}
	return nil
}
