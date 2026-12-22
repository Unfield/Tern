package nativeapp

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/Unfield/Tern/internal/ui"
	"github.com/Unfield/Tern/mobile/dev"
)

// DefaultPort is tern native dev's port. It is fixed, so that the dev host
// finds the server when it is opened from the home screen.
const DefaultPort = 8790

// DevOptions configure Dev.
type DevOptions struct {
	// AppDir is the app's directory.
	AppDir string
	// Port is the server's; default DefaultPort.
	Port int
	// Simulator is the Simulator's UDID or name; default: the booted one.
	Simulator string
	// Device, if set, runs the app on this iPhone (devicectl's identifier
	// or name), signed with Team, instead of the Simulator.
	Device string
	Team   string
	// HostID is the dev host's bundle identifier.
	HostID string
	// LANHost is the address the iPhone reaches this Mac at; default: the
	// first IPv4 address of the local network.
	LANHost string
	// Server is the app's server; default: tern.json's mobile.server, or
	// tern dev's default address (port 5173) on this Mac, or none for an
	// app whose pages all render on the device.
	Server string
	// RebuildHost builds the dev host again even if it is up to date.
	RebuildHost bool
	// BuildOnly builds the dev host and stops.
	BuildOnly bool
	// Android runs the app on an Android emulator or phone instead, the
	// one with adb serial Serial (default: the only one connected).
	Android bool
	Serial  string
	// Mac runs the dev host as a Mac app on this Mac (Mac Catalyst,
	// experimental), connected to the dev server on localhost.
	Mac     bool
	Out     io.Writer
	Verbose bool
}

// DefaultHostID is the dev host's bundle identifier for team ("" for the
// Simulator): identifiers are unique across teams, so each team has its own.
func DefaultHostID(team string) string {
	if team == "" {
		return "land.tern.devhost"
	}
	return "land.tern.devhost." + strings.ToLower(team)
}

// DevDir is where the dev host is built, in the user's cache directory,
// with symbolic links resolved: with the cache linked to another disk,
// Xcode would see one file under two paths, and Swift's module scanner
// crashes on that.
func DevDir() (string, error) {
	c, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	if r, err := filepath.EvalSymlinks(c); err == nil {
		c = r
	}
	return filepath.Join(c, "tern", "native", "devhost"), nil
}

// Dev runs tern native dev: it serves the app's bundle, rebuilds it on
// every change, and runs the dev host on the Simulator or an iPhone,
// which reloads the bundle after each build. It returns when ctx ends.
func Dev(ctx context.Context, o DevOptions) error {
	p := ui.New(o.Out)
	c, err := LoadConfig(o.AppDir)
	if err != nil {
		return err
	}
	if o.Port == 0 {
		o.Port = DefaultPort
	}
	if o.Device != "" && o.Team == "" {
		o.Team = c.IOS.Team
	}
	if o.Device != "" && o.Team == "" {
		return errors.New("running on a device needs a team to sign the dev host: -team TEAMID or mobile.ios.team in tern.json")
	}
	if o.HostID == "" {
		o.HostID = DefaultHostID(o.Team)
	}
	if o.Mac && (o.Android || o.Device != "" || o.Simulator != "") {
		return errors.New("-mac runs the app on this Mac: leave out -android, -device and -sim")
	}
	var droid *androidTarget
	if o.Android {
		if droid, err = findAndroidTarget(o.Serial, o.BuildOnly); err != nil {
			return err
		}
	}

	// The server first: the bundle builds while the dev host does.
	srv := NewServer(c.Props)
	srv.Static = filepath.Join(o.AppDir, "static")
	addr := "127.0.0.1"
	url := "http://127.0.0.1:" + strconv.Itoa(o.Port)
	if o.Device != "" {
		addr = "0.0.0.0"
		if o.LANHost == "" {
			o.LANHost = lanAddress()
		}
		if o.LANHost == "" {
			return errors.New("no local network address: connect to Wi-Fi, or pass -lan")
		}
		url = "http://" + o.LANHost + ":" + strconv.Itoa(o.Port)
	}
	if o.Server == "" {
		o.Server = c.Server
	}
	// An app whose pages all render on the device has no server unless
	// it names one: nothing defaults to tern dev's.
	noServer := false
	if o.Server == "" && hasPages(o.AppDir) {
		if pages, err := serverPages(o.AppDir); err == nil && len(pages) == 0 {
			noServer = true
		}
	}
	if droid != nil {
		if url, err = droid.reach(o.Port); err != nil {
			return err
		}
		if o.Server == "" && !noServer {
			o.Server = "http://127.0.0.1:5173"
		}
		if o.Server != "" {
			if o.Server, err = droid.server(o.Server); err != nil {
				return err
			}
		}
	}
	if o.Server == "" && !noServer {
		// tern dev's default: the iPhone reaches it on the local network
		// if it runs with -host 0.0.0.0.
		host := "127.0.0.1"
		if o.Device != "" {
			host = o.LANHost
		}
		o.Server = "http://" + host + ":5173"
	}
	srv.SetApp(c.Name, strings.TrimRight(o.Server, "/"))
	srv.SetLook(c.Appearance, c.Tint, c.Navbar)
	var ln net.Listener
	if !o.BuildOnly {
		ln, err = net.Listen("tcp", net.JoinHostPort(addr, strconv.Itoa(o.Port)))
		if err != nil {
			return fmt.Errorf("tern native dev's port %d: %w (is it running already?)", o.Port, err)
		}
		hs := &http.Server{Handler: srv, ReadHeaderTimeout: 10 * time.Second}
		go func() { _ = hs.Serve(ln) }()
		defer func() { _ = hs.Close() }()
		srv.OnLog = func(e dev.LogEntry) { printLog(p, srv, e) }

		stop, first, err := watchBundle(o.AppDir, c, srv, p)
		if err != nil {
			return err
		}
		defer stop()
		select {
		case <-first:
		case <-time.After(2 * time.Minute):
			return errors.New("the first build of the bundle took longer than 2 minutes")
		case <-ctx.Done():
			return nil
		}
	}

	target := Target{Device: o.Device != "", Team: o.Team, Release: true, Android: o.Android, Mac: o.Mac}
	app, err := DevHost(o.AppDir, target, o.HostID, o.RebuildHost, o.Out, o.Verbose)
	if err != nil {
		return err
	}
	if o.BuildOnly {
		p.Success("dev host: %s", app)
		return nil
	}
	var macApp *macProcess
	switch {
	case o.Mac:
		macApp, err = runOnMac(app, url, o.Verbose, o.Out)
		if err == nil {
			p.Printf("  %s running on this Mac\n", p.Green("✓"))
			// The dev host is quit with tern native dev.
			defer quitMac(macApp)
		}
	case droid != nil:
		err = droid.run(app, o.HostID, url, p)
	case o.Device != "":
		err = runOnDevice(o.Device, app, o.HostID, url)
		if errors.Is(err, errLocked) {
			// The dev host finds tern native dev by itself when it opens.
			p.Printf("  %s the iPhone is locked: unlock it and open Tern Dev\n", p.Yellow("!"))
			err = nil
		}
	default:
		err = runOnSimulator(o.Simulator, app, o.HostID, url, p)
	}
	if err != nil {
		return err
	}
	p.Println()
	p.Printf("  %s %s\n", p.Brand(p.Bold("tern native dev")), p.Dim(url))
	shown := o.Server
	if shown == "" {
		shown = "none: every page renders on the device"
	}
	p.Printf("  %s %s\n", p.Dim("app server"), p.Dim(shown))
	p.Printf("  %s\n\n", p.Dim("Edit a component and save: the app reloads. Ctrl-C stops."))
	if macApp != nil {
		// Quitting the Mac app ends tern native dev too.
		select {
		case <-ctx.Done():
		case <-macApp.exited:
			p.Printf("  %s\n", p.Dim("the dev host quit"))
		}
		return nil
	}
	<-ctx.Done()
	return nil
}

// runOnMac starts the dev host, a Mac Catalyst app, with the server's URL:
// its executable directly, so that tern native dev can quit it when it
// stops. Its output goes to out with verbose (the app's console lines
// come through the dev server either way).
func runOnMac(app, url string, verbose bool, out io.Writer) (*macProcess, error) {
	exe, err := macExecutable(app)
	if err != nil {
		return nil, err
	}
	// -ApplePersistenceIgnoreState: no dialog about restoring windows
	// after the dev host crashed.
	cmd := exec.Command(exe, "-TernDevURL", url, "-ApplePersistenceIgnoreState", "YES")
	if verbose {
		cmd.Stdout, cmd.Stderr = out, out
	}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("starting the dev host: %w", err)
	}
	m := &macProcess{cmd: cmd, exited: make(chan struct{})}
	go func() { _ = cmd.Wait(); close(m.exited) }()
	// The app comes to the front itself (TernMac.activate): open -a
	// would start a second one.
	return m, nil
}

// macProcess is the dev host runOnMac started; exited is closed when it
// ends.
type macProcess struct {
	cmd    *exec.Cmd
	exited chan struct{}
}

// quitMac ends the dev host started by runOnMac: SIGTERM, then SIGKILL
// if it is still there after a few seconds.
func quitMac(m *macProcess) {
	select {
	case <-m.exited:
		return
	default:
	}
	_ = m.cmd.Process.Signal(syscall.SIGTERM)
	select {
	case <-m.exited:
	case <-time.After(3 * time.Second):
		_ = m.cmd.Process.Kill()
	}
}

// macExecutable is the executable of a Mac app bundle: Contents/MacOS/
// and the bundle's CFBundleExecutable, which is the app's name.
func macExecutable(app string) (string, error) {
	exe := filepath.Join(app, "Contents", "MacOS", strings.TrimSuffix(filepath.Base(app), ".app"))
	if _, err := os.Stat(exe); err != nil {
		return "", fmt.Errorf("the Mac app %s has no executable: %w", app, err)
	}
	return exe, nil
}

// printLog prints what the app sent.
func printLog(p *ui.Printer, srv *Server, e dev.LogEntry) {
	switch e.Level {
	case "reload":
		m := e.Millis
		p.Printf("  %s v%d on screen %s after the build started %s\n", p.Green("↻"), e.Version,
			p.Bold(fmt.Sprintf("%.0f ms", float64(srv.SinceBuild().Microseconds())/1000)),
			p.Dim(fmt.Sprintf("(in the app %.0f ms: fetch %.0f, start %.0f, views %.0f)", m["total"], m["fetch"], m["mount"], m["apply"])))
	case "error":
		p.Printf("  %s %s\n", p.Red("app error"), indent(e.Message))
	case "warn":
		p.Printf("  %s %s\n", p.Yellow("console.warn"), indent(e.Message))
	default:
		p.Printf("  %s %s\n", p.Dim("console."+e.Level), indent(e.Message))
	}
}

func indent(s string) string { return strings.ReplaceAll(s, "\n", "\n    ") }

// watchBundle runs Vite's watcher: every build goes to srv. first is
// closed after the first build (or failure).
func watchBundle(appDir string, c Config, srv *Server, p *ui.Printer) (stop func(), first chan struct{}, err error) {
	if err := genRoutes(appDir); err != nil {
		return nil, nil, err
	}
	out := filepath.Join(appDir, ".tern", "native", "dev")
	abs, err := filepath.Abs(appDir)
	if err != nil {
		return nil, nil, err
	}
	cmd, err := nodeCommand(appDir, watchScript, map[string]any{"entry": c.Entry, "outDir": out, "sourcemap": true})
	if err != nil {
		return nil, nil, err
	}
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, nil, err
	}
	cmd.Stderr = p.Writer()
	if err := cmd.Start(); err != nil {
		return nil, nil, fmt.Errorf("node: %w", err)
	}
	first = make(chan struct{})
	once := false
	done := func() {
		if !once {
			once = true
			close(first)
		}
	}
	go func() {
		readEvents(stdout, p.Writer(), func(e nodeEvent) {
			switch e.Type {
			case "start":
				srv.Building()
			case "built":
				if err := srv.UpdateFrom(out); err != nil {
					srv.Fail(err.Error())
				}
				p.Printf("  %s bundle v%d built in %.0f ms\n", p.Green("✓"), srv.Version(), e.MS)
			case "error":
				msg := strings.ReplaceAll(e.describe(), abs+string(filepath.Separator), "")
				srv.Fail(msg)
				p.Printf("  %s %s\n", p.Red("build failed"), indent(msg))
			}
			done()
		})
		done()
	}()
	stop = func() {
		_ = stdin.Close()
		ch := make(chan struct{})
		go func() { _ = cmd.Wait(); close(ch) }()
		select {
		case <-ch:
		case <-time.After(3 * time.Second):
			_ = cmd.Process.Kill()
		}
	}
	return stop, first, nil
}

// DevHost returns the dev host app for target, built once into DevDir:
// it is built again only when Tern's sources, the app's native modules,
// the target, the team or the bundle identifier change, or with rebuild.
// Apps with the same modules (all that have only secure storage) share
// a dev host.
func DevHost(appDir string, target Target, hostID string, rebuild bool, out io.Writer, verbose bool) (string, error) {
	p := ui.New(out)
	base, err := DevDir()
	if err != nil {
		return "", err
	}
	tern, mobile, goVersion, err := ResolveTern(appDir)
	if err != nil {
		return "", err
	}
	c, err := LoadConfig(appDir)
	if err != nil {
		return "", err
	}
	mods, err := ResolveModules(appDir, c)
	if err != nil {
		return "", err
	}
	var modKey []string
	for _, m := range mods {
		modKey = append(modKey, m.Import, m.Dir)
	}
	host := bonjourName()
	proj := &Project{
		Dev:       true,
		Android:   target.Android,
		Mac:       target.Mac,
		Config:    Config{Name: "Tern Dev", BundleID: hostID, Version: "1.0", Build: "1"},
		Tern:      tern,
		Mobile:    mobile,
		GoVersion: goVersion,
		DevURL:    "http://" + host + ".local:" + strconv.Itoa(DefaultPort),
		Modules:   mods,
	}
	proj.Config.IOS.DeploymentTarget = MinIOS
	// The app's URL schemes, so that their links open the dev host
	// (universal links and App Links need the app's own signing).
	proj.Config.Scheme, proj.Config.Schemes = c.Scheme, c.Schemes
	for _, s := range c.URLSchemes() {
		modKey = append(modKey, "scheme:"+s)
	}
	key := sha256.Sum256([]byte(strings.Join(append([]string{tern.Dir, tern.Version, mobile, target.sdk(), target.Team, hostID, host}, modKey...), "\x00")))
	proj.Dir = filepath.Join(base, hex.EncodeToString(key[:6]))
	if target.Android {
		proj.Dir = filepath.Join(base, "android-"+hex.EncodeToString(key[:6]))
	}
	tools := &Tools{Log: out, Verbose: verbose}
	if err := tools.PrepareModules(proj, appDir); err != nil {
		return "", err
	}
	if err := proj.PrepareBinaries(target, out); err != nil {
		return "", err
	}
	if err := proj.GenerateNative(); err != nil {
		return "", err
	}
	var modDirs []string
	for _, m := range proj.Modules {
		modDirs = append(modDirs, m.Dir)
	}
	stamp, err := sourceStamp(proj.Dir, tern.Dir, target, modDirs)
	if err != nil {
		return "", err
	}
	// The modules' prebuilt libraries: a new build of one rebuilds the
	// dev host.
	if bs, err := proj.binariesStamp(); err != nil {
		return "", err
	} else if bs != "" {
		stamp += " " + bs
	}
	app := filepath.Join(proj.Dir, "products", target.config()+"-"+target.sdk(), proj.Config.ProjectName()+".app")
	if target.Android {
		app = filepath.Join(proj.Dir, "android", proj.Config.ProjectName()+".apk")
	}
	stampFile := filepath.Join(proj.Dir, "stamp")
	if old, err := os.ReadFile(stampFile); err == nil && string(old) == stamp && !rebuild {
		if _, err := os.Stat(app); err == nil {
			return app, nil
		}
	}
	p.Printf("  %s %s\n", p.Cyan("building the dev host"), p.Dim("(once per Tern version; a few minutes)"))
	t := time.Now()
	var built string
	if target.Android {
		sdk, err := FindAndroidSDK()
		if err != nil {
			return "", err
		}
		aar, err := tools.BindAndroid(proj, sdk)
		if err != nil {
			return "", err
		}
		if built, err = tools.APK(proj, sdk, aar); err != nil {
			return "", err
		}
	} else {
		work, err := os.MkdirTemp("", "tern-native-")
		if err != nil {
			return "", err
		}
		defer func() { _ = os.RemoveAll(work) }()
		if err := tools.Bind(proj, target, work); err != nil {
			return "", err
		}
		if built, err = tools.Xcode(proj, target); err != nil {
			return "", err
		}
	}
	if err := os.WriteFile(stampFile, []byte(stamp), 0o644); err != nil {
		return "", err
	}
	p.Printf("  %s dev host built in %s\n", p.Green("✓"), time.Since(t).Round(time.Second))
	return built, nil
}

// sourceStamp describes the sources the dev host is built from: the Go
// packages the binding package imports from Tern, and the Swift or Java
// host.
func sourceStamp(modDir, ternDir string, target Target, moduleDirs []string) (string, error) {
	goos := hostOS(target)
	host := filepath.Join(ternDir, "mobile", "ios")
	if target.Android {
		host = filepath.Join(ternDir, "mobile", "android")
	}
	cmd := exec.Command("go", "list", "-deps", "-f", "{{.Dir}}", "./"+bindPkg)
	cmd.Dir = modDir
	cmd.Env = append(os.Environ(), "GOOS="+goos, "GOARCH=arm64", "CGO_ENABLED=1")
	outb, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("go list in the dev host: %w", err)
	}
	var dirs []string
	for _, d := range strings.Split(strings.TrimSpace(string(outb)), "\n") {
		if strings.HasPrefix(d, ternDir) {
			dirs = append(dirs, d)
		}
	}
	dirs = append(dirs, host)
	// The modules' packages and their glue, wherever they are.
	glue := map[string]bool{}
	for _, d := range moduleDirs {
		if !strings.HasPrefix(d, ternDir) {
			dirs = append(dirs, d)
		}
		for _, sub := range []string{"ios", "android"} {
			if g := filepath.Join(d, sub); isDir(g) {
				dirs = append(dirs, g)
				glue[g] = true
			}
		}
	}
	sort.Strings(dirs)
	h := sha256.New()
	for _, d := range dirs {
		err := filepath.WalkDir(d, func(path string, e fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if e.IsDir() {
				if path != d && !strings.HasPrefix(d, host) && !glue[d] {
					return filepath.SkipDir // a package's own files only
				}
				return nil
			}
			if ext := filepath.Ext(path); ext != ".go" && ext != ".swift" && ext != ".java" || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			info, err := e.Info()
			if err != nil {
				return err
			}
			fmt.Fprintf(h, "%s %d %d\n", path, info.Size(), info.ModTime().UnixNano())
			return nil
		})
		if err != nil {
			return "", err
		}
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// bonjourName is this Mac's name on the local network, without
// ".local": its LocalHostName, which Bonjour answers for. os.Hostname may
// be a DNS name from the router, such as "mac.fritz.box", that
// "mac.fritz.box.local" doesn't resolve.
func bonjourName() string {
	if out, err := exec.Command("scutil", "--get", "LocalHostName").Output(); err == nil {
		if name := strings.TrimSpace(string(out)); name != "" {
			return name
		}
	}
	host, _ := os.Hostname()
	host, _, _ = strings.Cut(strings.TrimSuffix(host, ".local"), ".")
	return host
}

// lanAddress is this Mac's IPv4 address on the local network.
func lanAddress() string {
	ifs, err := net.Interfaces()
	if err != nil {
		return ""
	}
	sort.SliceStable(ifs, func(i, j int) bool { return ifs[i].Name == "en0" && ifs[j].Name != "en0" })
	for _, in := range ifs {
		if in.Flags&net.FlagUp == 0 || in.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, _ := in.Addrs()
		for _, a := range addrs {
			if ipn, ok := a.(*net.IPNet); ok && ipn.IP.To4() != nil && !ipn.IP.IsLinkLocalUnicast() {
				return ipn.IP.String()
			}
		}
	}
	return ""
}

type simDevice struct {
	UDID, Name, State string
	IsAvailable       bool
}

// findSimulator finds the Simulator want (a name or UDID), or the booted
// iPhone, and boots it if it isn't.
func findSimulator(want string, p *ui.Printer) (*simDevice, error) {
	out, err := exec.Command("xcrun", "simctl", "list", "devices", "available", "-j").Output()
	if err != nil {
		return nil, fmt.Errorf("xcrun simctl list: %w", err)
	}
	var list struct{ Devices map[string][]simDevice }
	if err := json.Unmarshal(out, &list); err != nil {
		return nil, err
	}
	var all []simDevice
	runtimes := make([]string, 0, len(list.Devices))
	for r := range list.Devices {
		runtimes = append(runtimes, r)
	}
	sort.Sort(sort.Reverse(sort.StringSlice(runtimes)))
	for _, r := range runtimes {
		all = append(all, list.Devices[r]...)
	}
	var sim *simDevice
	for i, d := range all {
		if want != "" && (d.UDID == want || d.Name == want) || want == "" && d.State == "Booted" && strings.HasPrefix(d.Name, "iPhone") {
			sim = &all[i]
			break
		}
	}
	if sim == nil {
		if want != "" {
			return nil, fmt.Errorf("no Simulator %q (xcrun simctl list devices)", want)
		}
		return nil, errors.New("no iPhone Simulator is booted: boot one, or pass -sim NAME")
	}
	if sim.State != "Booted" {
		p.Printf("  booting %s\n", sim.Name)
		if out, err := exec.Command("xcrun", "simctl", "boot", sim.UDID).CombinedOutput(); err != nil {
			return nil, fmt.Errorf("xcrun simctl boot: %w: %s", err, out)
		}
		_ = exec.Command("open", "-a", "Simulator", "--args", "-CurrentDeviceUDID", sim.UDID).Run()
	}
	return sim, nil
}

// runOnSimulator installs the dev host on the Simulator and launches it
// with the server's URL.
func runOnSimulator(want, app, id, url string, p *ui.Printer) error {
	sim, err := findSimulator(want, p)
	if err != nil {
		return err
	}
	if out, err := exec.Command("xcrun", "simctl", "install", sim.UDID, app).CombinedOutput(); err != nil {
		return fmt.Errorf("xcrun simctl install: %w: %s", err, out)
	}
	if out, err := exec.Command("xcrun", "simctl", "launch", "--terminate-running-process", sim.UDID, id, "-TernDevURL", url).CombinedOutput(); err != nil {
		return fmt.Errorf("xcrun simctl launch: %w: %s", err, out)
	}
	p.Printf("  %s running on %s\n", p.Green("✓"), sim.Name)
	return nil
}

// errLocked is runOnDevice's error when the dev host is installed but
// iOS doesn't launch it, because the iPhone is locked.
var errLocked = errors.New("the iPhone is locked")

// runOnDevice installs the dev host on an iPhone and launches it.
func runOnDevice(device, app, id, url string) error {
	if out, err := exec.Command("xcrun", "devicectl", "device", "install", "app", "--device", device, app).CombinedOutput(); err != nil {
		return fmt.Errorf("installing on %s: %w: %s", device, err, out)
	}
	out, err := exec.Command("xcrun", "devicectl", "device", "process", "launch", "--device", device, "--terminate-existing", "--", id, "-TernDevURL", url).CombinedOutput()
	if err != nil {
		if strings.Contains(string(out), "Locked") || strings.Contains(string(out), "locked") {
			return errLocked
		}
		return fmt.Errorf("launching on %s: %w: %s", device, err, out)
	}
	return nil
}
