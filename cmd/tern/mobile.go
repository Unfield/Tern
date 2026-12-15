package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/Unfield/Tern/internal/nativeapp"
	"github.com/Unfield/Tern/internal/ui"
)

const nativeUsage = `usage: tern native <command> [options]

Tern Native (experimental): runs the app's Svelte components as a native
iOS or Android app. The app's settings are tern.json's "mobile" section.

Commands:
  dev      run the app in the dev host on the Simulator (or -device, or an
           Android emulator or phone with -android), and reload it on
           every save
  build    build a release app for the Simulator, or for an iPhone with
           -device (an .app, and an .ipa for -device, in dist/ios), or an
           APK with -android (dist/android)
  bundle   compile the native bundle to a Go package (-o dir), for tests
           and headless runs

Run tern native <command> -h for its options. See docs/native.md.
`

// cmdNative runs tern native.
func cmdNative(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, nativeUsage)
		return 2
	}
	switch args[0] {
	case "dev":
		return cmdNativeDev(args[1:], stdout, stderr)
	case "build":
		return cmdNativeBuild(args[1:], stdout, stderr)
	case "bundle":
		return cmdNativeBundle(args[1:], stdout, stderr)
	case "help", "-h", "--help":
		fmt.Fprint(stdout, nativeUsage)
		return 0
	default:
		fmt.Fprint(stderr, nativeUsage)
		return 2
	}
}

func cmdNativeDev(args []string, stdout, stderr io.Writer) int {
	fl := flag.NewFlagSet("native dev", flag.ContinueOnError)
	fl.SetOutput(stderr)
	var o nativeapp.DevOptions
	fl.IntVar(&o.Port, "port", nativeapp.DefaultPort, "the dev server's port")
	fl.StringVar(&o.Simulator, "sim", "", "the Simulator's name or UDID (default: the booted iPhone)")
	fl.StringVar(&o.Device, "device", "", "run on this iPhone instead (devicectl's identifier or name)")
	fl.StringVar(&o.Team, "team", "", "the team that signs the dev host for a device (default: mobile.ios.team)")
	fl.StringVar(&o.HostID, "host-id", "", "the dev host's bundle identifier (default: land.tern.devhost, plus the team for a device)")
	fl.StringVar(&o.LANHost, "lan", "", "the address the iPhone reaches this Mac at (default: the local network's)")
	fl.StringVar(&o.Server, "server", "", "the app's server, such as http://127.0.0.1:5173 (default: mobile.server, or tern dev's address)")
	fl.BoolVar(&o.Android, "android", false, "run on an Android emulator or phone (adb) instead")
	fl.StringVar(&o.Serial, "serial", "", "with -android: the device's adb serial (default: the only one connected)")
	fl.BoolVar(&o.RebuildHost, "rebuild-host", false, "build the dev host again")
	fl.BoolVar(&o.BuildOnly, "build-host", false, "only build the dev host")
	fl.BoolVar(&o.Verbose, "v", false, "show the tools' output")
	if err := fl.Parse(args); err != nil {
		return 2
	}
	o.AppDir, o.Out = ".", stdout
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := nativeapp.Dev(ctx, o); err != nil {
		ui.New(stderr).Error(err)
		return 1
	}
	return 0
}

func cmdNativeBuild(args []string, stdout, stderr io.Writer) int {
	fl := flag.NewFlagSet("native build", flag.ContinueOnError)
	fl.SetOutput(stderr)
	device := fl.Bool("device", false, "build for iPhones, signed with -team (default: the Simulator)")
	team := fl.String("team", "", "the Apple developer team that signs it (default: mobile.ios.team)")
	debug := fl.Bool("debug", false, "build the Debug configuration")
	android := fl.Bool("android", false, "build an Android APK (arm64, signed with a debug key) instead")
	out := fl.String("o", "", "where the .app and .ipa go (default: dist/ios/iphonesimulator or dist/ios/iphoneos)")
	verbose := fl.Bool("v", false, "show the tools' output")
	if err := fl.Parse(args); err != nil {
		return 2
	}
	p := ui.New(stdout)
	t := time.Now()
	res, err := nativeapp.Build(nativeapp.BuildOptions{
		AppDir: ".", Out: *out, Log: stdout, Verbose: *verbose,
		Target: nativeapp.Target{Device: *device, Team: *team, Release: !*debug, Android: *android},
	})
	if err != nil {
		ui.New(stderr).Error(err)
		return 1
	}
	p.Success("%s in %s", res.App, ui.Duration(time.Since(t)))
	if res.IPA != "" {
		p.Success("%s", res.IPA)
	}
	return 0
}

func cmdNativeBundle(args []string, stdout, stderr io.Writer) int {
	fl := flag.NewFlagSet("native bundle", flag.ContinueOnError)
	fl.SetOutput(stderr)
	out := fl.String("o", "", "the Go package's directory; its name is the package's (required)")
	if err := fl.Parse(args); err != nil {
		return 2
	}
	if *out == "" {
		fmt.Fprintln(stderr, "usage: tern native bundle -o dir")
		return 2
	}
	c, err := nativeapp.LoadConfig(".")
	if err != nil {
		ui.New(stderr).Error(err)
		return 1
	}
	res, err := nativeapp.Bundle(".", c, *out, stderr)
	if err != nil {
		ui.New(stderr).Error(err)
		return 1
	}
	p := ui.New(stdout)
	p.Success("%s: %d modules, %s of Go", filepath.Join(*out, "bundle.go"), res.Modules, ui.Size(int64(res.Size)))
	for _, pr := range res.Problems {
		p.Warn("not supported: %s", pr)
	}
	return 0
}
