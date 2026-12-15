package nativeapp

import (
	"errors"
	"fmt"
	"net/url"
	"os/exec"
	"strconv"
	"strings"

	"github.com/Unfield/Tern/internal/ui"
)

// androidTarget is the emulator or phone tern native dev -android runs
// the dev host on, through adb.
type androidTarget struct {
	sdk    *AndroidSDK
	serial string
	// emulator reaches this Mac at 10.0.2.2; a phone over USB through
	// adb reverse.
	emulator bool
}

// emulatorHost is the address of the Mac's loopback in the Android
// emulator.
const emulatorHost = "10.0.2.2"

// findAndroidTarget finds the SDK and the device: serial, or the only
// one adb lists. With buildOnly no device is needed.
func findAndroidTarget(serial string, buildOnly bool) (*androidTarget, error) {
	sdk, err := FindAndroidSDK()
	if err != nil {
		return nil, err
	}
	t := &androidTarget{sdk: sdk, serial: serial}
	if buildOnly {
		return t, nil
	}
	out, err := exec.Command(sdk.ADB(), "devices").Output()
	if err != nil {
		return nil, fmt.Errorf("adb devices: %w", err)
	}
	devices := parseADBDevices(string(out))
	if serial == "" {
		switch len(devices) {
		case 0:
			return nil, errors.New("no Android device or emulator is connected: start an emulator (emulator -avd NAME) or connect a phone with USB debugging")
		case 1:
			t.serial = devices[0]
		default:
			return nil, fmt.Errorf("several Android devices are connected (%s): pass -serial", strings.Join(devices, ", "))
		}
	} else if !contains(devices, serial) {
		return nil, fmt.Errorf("adb doesn't list %s (adb devices: %s)", serial, strings.Join(devices, ", "))
	}
	t.emulator = strings.HasPrefix(t.serial, "emulator-")
	return t, nil
}

// parseADBDevices returns the serials of the devices adb devices lists as
// ready ("device", not "offline" or "unauthorized").
func parseADBDevices(out string) []string {
	var list []string
	for _, l := range strings.Split(out, "\n") {
		f := strings.Fields(l)
		if len(f) == 2 && f[1] == "device" {
			list = append(list, f[0])
		}
	}
	return list
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

func (t *androidTarget) adb(args ...string) ([]byte, error) {
	cmd := exec.Command(t.sdk.ADB(), append([]string{"-s", t.serial}, args...)...)
	cmd.Env = t.sdk.env()
	return cmd.CombinedOutput()
}

// reach returns the URL the device reaches tern native dev at, on this
// Mac's loopback port: the emulator's 10.0.2.2, or for a phone the same
// port on its own loopback, forwarded with adb reverse.
func (t *androidTarget) reach(port int) (string, error) {
	if t.emulator {
		return "http://" + emulatorHost + ":" + strconv.Itoa(port), nil
	}
	p := "tcp:" + strconv.Itoa(port)
	if out, err := t.adb("reverse", p, p); err != nil {
		return "", fmt.Errorf("adb reverse %s: %w: %s", p, err, out)
	}
	return "http://127.0.0.1:" + strconv.Itoa(port), nil
}

// server returns the app's server as the device reaches it: one on this
// Mac's loopback through reach's way, others as they are.
func (t *androidTarget) server(s string) (string, error) {
	return deviceURL(s, t.emulator, func(port int) error {
		p := "tcp:" + strconv.Itoa(port)
		if out, err := t.adb("reverse", p, p); err != nil {
			return fmt.Errorf("adb reverse %s: %w: %s", p, err, out)
		}
		return nil
	})
}

// deviceURL rewrites a URL on this Mac's loopback for an Android device:
// in the emulator its host becomes 10.0.2.2; for a phone it stays, and
// forward makes the port reach the Mac.
func deviceURL(s string, emulator bool, forward func(port int) error) (string, error) {
	u, err := url.Parse(s)
	if err != nil {
		return "", fmt.Errorf("the app's server %q: %w", s, err)
	}
	h := u.Hostname()
	if h != "127.0.0.1" && h != "localhost" && h != "::1" {
		return s, nil
	}
	port := u.Port()
	if port == "" {
		port = "80"
		if u.Scheme == "https" {
			port = "443"
		}
	}
	if emulator {
		u.Host = emulatorHost + ":" + port
		return u.String(), nil
	}
	n, err := strconv.Atoi(port)
	if err != nil {
		return "", fmt.Errorf("the app's server %q: port %q", s, port)
	}
	return s, forward(n)
}

// run installs the dev host's APK and starts it with tern native dev's
// URL.
func (t *androidTarget) run(apk, id, devURL string, p *ui.Printer) error {
	out, err := t.adb("install", "-r", "-t", apk)
	if err != nil && strings.Contains(string(out), "INSTALL_FAILED_UPDATE_INCOMPATIBLE") {
		// Signed with another key: the old one goes first.
		_, _ = t.adb("uninstall", id)
		out, err = t.adb("install", "-r", "-t", apk)
	}
	if err != nil {
		return fmt.Errorf("adb install: %w: %s", err, out)
	}
	out, err = t.adb("shell", "am", "start", "-S", "-n", id+"/land.tern.host.TernActivity", "--es", "TernDevURL", devURL)
	if err != nil {
		return fmt.Errorf("adb shell am start: %w: %s", err, out)
	}
	if strings.Contains(string(out), "Error") {
		return fmt.Errorf("adb shell am start: %s", out)
	}
	name := t.serial
	if t.emulator {
		name += " (emulator)"
	}
	p.Printf("  %s running on %s\n", p.Green("✓"), name)
	return nil
}
