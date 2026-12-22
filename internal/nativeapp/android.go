package nativeapp

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"html"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// Android builds use the Android SDK's command-line tools directly: gomobile
// bind makes the Go side an .aar, javac compiles Tern's Java host
// (mobile/android) and the app's own Java sources, d8 makes the dex, aapt2
// links the manifest, and zipalign and apksigner finish the APK. There is
// no Gradle and nothing to download: the SDK, its NDK and a JDK are all a
// build needs, and a build is the same offline.

// The Android versions builds target: the lowest the host supports
// (Android 11), and the one apps are tested against.
const (
	androidMinSDK    = 30
	androidTargetSDK = 36
)

// androidArch is the ABI of release builds and the dev host: arm64,
// which phones and the emulator on Apple silicon run.
const androidArch = "arm64"

// androidABIs are the ABIs a build may have (-abi), by name, with their
// GOARCH: x86_64 is for the emulator on Intel and AMD machines, as on CI.
var androidABIs = map[string]string{"arm64-v8a": "arm64", "x86_64": "amd64"}

// gomobileAndroidTargets is gomobile's -target for p's ABIs.
func (p *Project) gomobileAndroidTargets() string {
	if len(p.ABIs) == 0 {
		return "android/" + androidArch
	}
	var ts []string
	for _, a := range p.ABIs {
		ts = append(ts, "android/"+androidABIs[a])
	}
	return strings.Join(ts, ",")
}

// AndroidSDK is where the Android tools are.
type AndroidSDK struct {
	// Home is the SDK (ANDROID_HOME).
	Home string
	// NDK is the NDK gomobile compiles Go with.
	NDK string
	// BuildTools is a build-tools directory (aapt2, d8, zipalign, apksigner).
	BuildTools string
	// Jar is the android.jar Java compiles against (with the build
	// tools' core-lambda-stubs.jar, for lambdas).
	Jar string
	// JavaHome is a JDK (17 or newer).
	JavaHome string
}

// FindAndroidSDK finds the Android SDK, its newest NDK, build tools and
// platform, and a JDK: ANDROID_HOME (or ANDROID_SDK_ROOT, else Android
// Studio's default place), ANDROID_NDK_HOME, JAVA_HOME (else
// /usr/libexec/java_home).
func FindAndroidSDK() (*AndroidSDK, error) {
	s := &AndroidSDK{Home: os.Getenv("ANDROID_HOME")}
	if s.Home == "" {
		s.Home = os.Getenv("ANDROID_SDK_ROOT")
	}
	if s.Home == "" {
		home, _ := os.UserHomeDir()
		for _, d := range []string{filepath.Join(home, "Library", "Android", "sdk"), filepath.Join(home, "Android", "Sdk")} {
			if isDir(d) {
				s.Home = d
				break
			}
		}
	}
	if s.Home == "" || !isDir(s.Home) {
		return nil, errors.New("no Android SDK: install Android Studio's SDK, or set ANDROID_HOME")
	}
	s.NDK = os.Getenv("ANDROID_NDK_HOME")
	if s.NDK == "" {
		s.NDK = newest(filepath.Join(s.Home, "ndk"), func(d string) bool { return isDir(filepath.Join(d, "toolchains")) })
	}
	if s.NDK == "" {
		return nil, fmt.Errorf("no NDK in %s/ndk: install one with sdkmanager \"ndk;27.1.12297006\", or set ANDROID_NDK_HOME", s.Home)
	}
	s.BuildTools = newest(filepath.Join(s.Home, "build-tools"), func(d string) bool {
		return isFile(filepath.Join(d, "aapt2")) && isFile(filepath.Join(d, "d8")) && isFile(filepath.Join(d, "apksigner"))
	})
	if s.BuildTools == "" {
		return nil, fmt.Errorf("no build tools in %s/build-tools: install them with sdkmanager \"build-tools;36.0.0\"", s.Home)
	}
	platform := newest(filepath.Join(s.Home, "platforms"), func(d string) bool {
		return isFile(filepath.Join(d, "android.jar")) && apiLevel(filepath.Base(d)) >= androidTargetSDK
	})
	if platform == "" {
		return nil, fmt.Errorf("no Android platform %d or newer in %s/platforms: install one with sdkmanager \"platforms;android-%d\"", androidTargetSDK, s.Home, androidTargetSDK)
	}
	s.Jar = filepath.Join(platform, "android.jar")
	s.JavaHome = os.Getenv("JAVA_HOME")
	if s.JavaHome == "" {
		if out, err := exec.Command("/usr/libexec/java_home").Output(); err == nil {
			s.JavaHome = strings.TrimSpace(string(out))
		}
	}
	if s.JavaHome == "" || !isFile(filepath.Join(s.JavaHome, "bin", "javac")) {
		return nil, errors.New("no JDK: install one (17 or newer, such as Android Studio's) and set JAVA_HOME")
	}
	return s, nil
}

// apiLevel reads a platform directory's API level: android-36, android-36.1.
func apiLevel(name string) int {
	v := strings.TrimPrefix(name, "android-")
	v, _, _ = strings.Cut(v, ".")
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0
	}
	return n
}

// newest returns the directory in dir with the highest version for its
// name that ok accepts.
func newest(dir string, ok func(string) bool) string {
	es, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}
	var names []string
	for _, e := range es {
		if e.IsDir() && ok(filepath.Join(dir, e.Name())) {
			names = append(names, e.Name())
		}
	}
	if len(names) == 0 {
		return ""
	}
	sort.Slice(names, func(i, j int) bool { return versionLess(names[i], names[j]) })
	return filepath.Join(dir, names[len(names)-1])
}

// versionLess compares dotted versions with an optional prefix, number by
// number: 9.0.0 < 27.1.12297006, android-36 < android-36.1.
func versionLess(a, b string) bool {
	num := func(s string) []int {
		s = strings.TrimPrefix(s, "android-")
		var out []int
		for _, p := range strings.FieldsFunc(s, func(r rune) bool { return r == '.' || r == '-' }) {
			n, _ := strconv.Atoi(p)
			out = append(out, n)
		}
		return out
	}
	x, y := num(a), num(b)
	for i := 0; i < len(x) && i < len(y); i++ {
		if x[i] != y[i] {
			return x[i] < y[i]
		}
	}
	return len(x) < len(y)
}

func isDir(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.IsDir()
}

func isFile(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}

// Tool returns the path of a build tool (aapt2, d8, zipalign, apksigner).
func (s *AndroidSDK) Tool(name string) string { return filepath.Join(s.BuildTools, name) }

// ADB returns adb's path: the SDK's, else adb on PATH.
func (s *AndroidSDK) ADB() string {
	p := filepath.Join(s.Home, "platform-tools", "adb")
	if isFile(p) {
		return p
	}
	if p, err := exec.LookPath("adb"); err == nil {
		return p
	}
	return p
}

// env is the environment the tools run in: the SDK, the NDK and the JDK
// first on PATH (apksigner and d8 are Java programs, and gomobile runs
// javac).
func (s *AndroidSDK) env() []string {
	ndk := s.NDK
	if p, err := spaceFree(ndk, "tern-ndk-"); err == nil {
		ndk = p
	}
	return append(os.Environ(), "ANDROID_HOME="+s.Home, "ANDROID_NDK_HOME="+ndk, "JAVA_HOME="+s.JavaHome,
		"PATH="+filepath.Join(s.JavaHome, "bin")+string(os.PathListSeparator)+os.Getenv("PATH"))
}

// spaceFree returns dir, or when its path has white space, a symbolic
// link to it whose path has none: gomobile passes the NDK's clang to
// cgo as CC with its flags after it ("CC=/path/clang --target=…"), and
// the go command splits CC at spaces, so an SDK in a folder such as
// "/Volumes/Data 1TB/Android/sdk" fails with "exec: /Volumes/Data: no
// such file". The link is in the system's temporary directory, named by
// a hash of dir, and made again if it points elsewhere.
func spaceFree(dir, prefix string) (string, error) {
	if dir == "" || !strings.ContainsAny(dir, " \t\n") {
		return dir, nil
	}
	sum := sha256.Sum256([]byte(dir))
	link := filepath.Join(os.TempDir(), prefix+hex.EncodeToString(sum[:6]))
	if strings.ContainsAny(link, " \t\n") {
		return "", fmt.Errorf("%s has a space in its path, and so has the temporary directory: move the SDK or set TMPDIR", dir)
	}
	if to, err := os.Readlink(link); err == nil && to == dir {
		return link, nil
	}
	_ = os.Remove(link)
	if err := os.Symlink(dir, link); err != nil {
		return "", err
	}
	return link, nil
}

func (t *Tools) runEnv(env []string, dir, name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Env = append(append([]string{}, env...), t.path())
	var out bytes.Buffer
	if t.Verbose {
		cmd.Stdout, cmd.Stderr = io.MultiWriter(&out, t.Log), io.MultiWriter(&out, t.Log)
	} else {
		cmd.Stdout, cmd.Stderr = &out, &out
	}
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s %s: %w\n%s", filepath.Base(name), strings.Join(args, " "), err, tail(out.String(), name))
	}
	return nil
}

// BindAndroid runs gomobile bind on the generated package for Android:
// android/ternnative.aar in the project.
func (t *Tools) BindAndroid(p *Project, sdk *AndroidSDK) (string, error) {
	aar := filepath.Join(p.Dir, "android", bindPkg+".aar")
	if err := os.MkdirAll(filepath.Dir(aar), 0o755); err != nil {
		return "", err
	}
	if err := t.buildGobind(p); err != nil {
		return "", err
	}
	// 16 KB pages: Google Play requires them of apps for Android 15 and
	// newer, and phones with 16 KB pages don't load a library aligned to
	// 4 KB, which the NDK's linker makes by default.
	//
	// madvdontneed=1: the Go runtime returns freed memory with MADV_FREE
	// on Android (GOOS android, where the MADV_DONTNEED default of linux
	// doesn't apply), and the kernel takes such pages back only under
	// memory pressure: until then they count to the app's memory (PSS),
	// so the trims after a long list (mobile's memory.go) showed no
	// effect. The variable is read before any Go code runs, so it is the
	// binary's default GODEBUG (gobind's own default is empty).
	err := t.runEnv(sdk.env(), p.Dir, "go", "tool", "gomobile", "bind", "-target", p.gomobileAndroidTargets(),
		"-androidapi", strconv.Itoa(androidMinSDK),
		"-ldflags", "-extldflags=-Wl,-z,max-page-size=16384 -X=runtime.godebugDefault=madvdontneed=1",
		"-o", aar, "./"+bindPkg)
	return aar, err
}

// HostSources returns the Java files of Tern's Android host.
func HostSources(ternDir string) ([]string, error) {
	return javaFiles(filepath.Join(ternDir, "mobile", "android"))
}

func javaFiles(dir string) ([]string, error) {
	var out []string
	err := filepath.WalkDir(dir, func(path string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !e.IsDir() && filepath.Ext(path) == ".java" {
			out = append(out, path)
		}
		return nil
	})
	return out, err
}

// androidBuild is what an APK and a bundle are made of: the dex, the
// native libraries by ABI and the compiled resources, in work.
type androidBuild struct {
	work, res string
	// dexes are classes.dex, classes2.dex, …: more than one only with
	// the Firebase libraries.
	dexes []string
	libs  map[string]string
	// libRes are the Firebase libraries' and the prebuilt AARs' compiled
	// resources, linked as overlays, and ids the resource IDs their R
	// classes were generated with, which every link keeps.
	libRes []string
	ids    string
	// native are the prebuilt libraries' native libraries by their name
	// in the APK (lib/<abi>/x.so), and assets their assets' folder.
	native map[string]string
	assets string
}

// compileAndroid compiles the Java host and the app's sources against the
// .aar's classes, dexes them and compiles the resources.
func (t *Tools) compileAndroid(p *Project, sdk *AndroidSDK, aar string) (*androidBuild, error) {
	work := filepath.Join(p.Dir, "android", "build")
	_ = os.RemoveAll(work)
	classes := filepath.Join(work, "classes")
	dex := filepath.Join(work, "dex")
	for _, d := range []string{classes, dex} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return nil, err
		}
	}
	// The .aar: the Go side's Java classes and its library.
	jar := filepath.Join(work, "ternnative.jar")
	libs, err := unpackAAR(aar, jar)
	if err != nil {
		return nil, err
	}
	srcs, err := HostSources(p.Tern.Dir)
	if err != nil {
		return nil, fmt.Errorf("the Android host's sources: %w", err)
	}
	for _, m := range p.Modules {
		if d := filepath.Join(m.Dir, "android"); isDir(d) {
			fs, err := javaFiles(d)
			if err != nil {
				return nil, fmt.Errorf("native module %s: %w", m.Import, err)
			}
			srcs = append(srcs, fs...)
		}
	}
	if !p.Dev {
		for _, s := range p.Config.Android.Sources {
			fs, err := javaFiles(filepath.Join(p.AppDir, s))
			if err != nil {
				return nil, fmt.Errorf("mobile.android.sources: %w", err)
			}
			srcs = append(srcs, fs...)
		}
	}
	env := sdk.env()
	fb := p.firebase
	lb := p.libraries
	b := &androidBuild{work: work, libs: libs, res: filepath.Join(work, "res.zip")}
	classpath := jar
	if fb != nil {
		// FCM: Tern's FCM code and the libraries' classes.
		fs, err := FCMSources(p.Tern.Dir)
		if err != nil {
			return nil, fmt.Errorf("the Android host's FCM sources: %w", err)
		}
		srcs = append(srcs, fs...)
		for _, j := range fb.Jars {
			classpath += string(os.PathListSeparator) + j
		}
	}
	if lb != nil {
		// Prebuilt libraries (android_libs.go): their classes, native
		// libraries and assets.
		for _, j := range lb.Jars {
			classpath += string(os.PathListSeparator) + j
		}
		b.native, b.assets = lb.Native, lb.Assets
	}
	if res, rpkgs := p.libraryResources(); fb != nil || len(res) > 0 || len(rpkgs) > 0 {
		// The R classes the libraries' code reads, generated with the
		// app's resources.
		gen, err := t.linkLibraryResources(p, sdk, b, res, rpkgs)
		if err != nil {
			return nil, err
		}
		rs, err := javaFiles(gen)
		if err != nil {
			return nil, err
		}
		srcs = append(srcs, rs...)
	}
	javac := filepath.Join(sdk.JavaHome, "bin", "javac")
	args := []string{"-source", "8", "-target", "8", "-Xlint:-options", "-encoding", "UTF-8",
		"-bootclasspath", sdk.Jar + string(os.PathListSeparator) + sdk.Tool("core-lambda-stubs.jar"), "-classpath", classpath, "-d", classes}
	if err := t.runEnv(env, work, javac, append(args, srcs...)...); err != nil {
		return nil, err
	}
	var classFiles []string
	_ = filepath.WalkDir(classes, func(path string, e fs.DirEntry, err error) error {
		if err == nil && !e.IsDir() && filepath.Ext(path) == ".class" {
			classFiles = append(classFiles, path)
		}
		return nil
	})
	d8 := append([]string{"--release", "--min-api", strconv.Itoa(androidMinSDK), "--lib", sdk.Jar, "--output", dex, jar}, classFiles...)
	if lb != nil {
		d8 = append(d8, lb.Jars...)
	}
	if fb != nil {
		libDex, err := t.firebaseDex(sdk, fb, b, classes, jar)
		if err != nil {
			return nil, err
		}
		d8 = append(d8, libDex...)
	}
	if err := t.runEnv(env, work, sdk.Tool("d8"), d8...); err != nil {
		return nil, err
	}
	if b.ids == "" {
		// The resources Generate wrote (the icon, the launch theme), compiled.
		if err := t.runEnv(env, work, sdk.Tool("aapt2"), "compile", "--dir", filepath.Join(p.Dir, "res"), "-o", b.res); err != nil {
			return nil, err
		}
	}
	if b.dexes, err = dexFiles(dex); err != nil {
		return nil, err
	}
	return b, nil
}

// dexFiles returns the dex files d8 wrote to dir in their order:
// classes.dex, classes2.dex, …
func dexFiles(dir string) ([]string, error) {
	var out []string
	for i := 1; ; i++ {
		name := "classes.dex"
		if i > 1 {
			name = "classes" + strconv.Itoa(i) + ".dex"
		}
		path := filepath.Join(dir, name)
		if !isFile(path) {
			break
		}
		out = append(out, path)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("d8 wrote no classes.dex to %s", dir)
	}
	return out, nil
}

// dexName is the name of the i-th dex file (from 0) in an APK.
func dexName(i int) string {
	if i == 0 {
		return "classes.dex"
	}
	return "classes" + strconv.Itoa(i+1) + ".dex"
}

// link runs aapt2 link: the manifest and the resources, in the binary
// format of an APK or, with proto, the protobuf format of a bundle.
func (t *Tools) link(p *Project, sdk *AndroidSDK, b *androidBuild, proto bool, out string) error {
	return t.runEnv(sdk.env(), b.work, sdk.Tool("aapt2"), linkArgs(p, sdk, b, proto, out)...)
}

// linkArgs are aapt2 link's arguments for link.
func linkArgs(p *Project, sdk *AndroidSDK, b *androidBuild, proto bool, out string) []string {
	args := []string{"link", "-o", out, "-I", sdk.Jar,
		"--manifest", filepath.Join(p.Dir, "AndroidManifest.xml"),
		"--min-sdk-version", strconv.Itoa(androidMinSDK), "--target-sdk-version", strconv.Itoa(androidTargetSDK),
		"--version-code", strconv.Itoa(p.Config.VersionCode()), "--version-name", p.Config.Version}
	if proto {
		args = append(args, "--proto-format")
	}
	args = append(args, b.res)
	if b.assets != "" {
		args = append(args, "-A", b.assets)
	}
	if len(b.libRes) > 0 {
		args = append(args, "--auto-add-overlay")
		if b.ids != "" {
			args = append(args, "--stable-ids", b.ids)
		}
		for _, r := range b.libRes {
			args = append(args, "-R", r)
		}
	}
	return args
}

// alignedAPK links the APK, adds the dex and the libraries and aligns
// it; it returns the unsigned, aligned APK.
func (t *Tools) alignedAPK(p *Project, sdk *AndroidSDK, b *androidBuild) (string, error) {
	base := filepath.Join(b.work, "base.apk")
	if err := t.link(p, sdk, b, false, base); err != nil {
		return "", err
	}
	unsigned := filepath.Join(b.work, "unsigned.apk")
	files := map[string]string{}
	for i, d := range b.dexes {
		files[dexName(i)] = d
	}
	for abi, path := range b.libs {
		files["lib/"+abi+"/libgojni.so"] = path
	}
	for name, path := range b.native {
		files[name] = path
	}
	if err := addToZip(base, unsigned, files); err != nil {
		return "", err
	}
	aligned := filepath.Join(b.work, "aligned.apk")
	if err := t.runEnv(sdk.env(), b.work, sdk.Tool("zipalign"), "-f", "-p", "4", unsigned, aligned); err != nil {
		return "", err
	}
	return aligned, nil
}

// APK builds the app's APK from the .aar gomobile made: the Java host
// and the app's sources compiled against the .aar's classes, dexed,
// linked with the manifest, aligned and signed with the debug key. It
// returns the APK's path in the project.
func (t *Tools) APK(p *Project, sdk *AndroidSDK, aar string) (string, error) {
	b, err := t.compileAndroid(p, sdk, aar)
	if err != nil {
		return "", err
	}
	aligned, err := t.alignedAPK(p, sdk, b)
	if err != nil {
		return "", err
	}
	ks, err := DebugKeystore(sdk)
	if err != nil {
		return "", err
	}
	apk := filepath.Join(p.Dir, "android", p.Config.ProjectName()+".apk")
	err = t.runEnv(sdk.env(), b.work, sdk.Tool("apksigner"), "sign", "--ks", ks, "--ks-pass", "pass:android",
		"--key-pass", "pass:android", "--ks-key-alias", "androiddebugkey", "--out", apk, aligned)
	if err != nil {
		return "", err
	}
	return apk, nil
}

// ReleaseAndroid builds the store build from the .aar: an App Bundle
// and an APK in out, both signed with the upload key. It checks the
// native library for 16 KB pages and the dev host's code.
func (t *Tools) ReleaseAndroid(p *Project, sdk *AndroidSDK, aar string, s AndroidSigning, out string) (apk, aab string, err error) {
	b, err := t.compileAndroid(p, sdk, aar)
	if err != nil {
		return "", "", err
	}
	for _, lib := range b.libs {
		if err := CheckNoDevCode(lib); err != nil {
			return "", "", err
		}
		if err := CheckPageSize(lib); err != nil {
			return "", "", err
		}
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return "", "", err
	}
	name := p.Config.ProjectName()
	aligned, err := t.alignedAPK(p, sdk, b)
	if err != nil {
		return "", "", err
	}
	apk = filepath.Join(out, name+".apk")
	_ = os.Remove(apk)
	if err := t.signAPK(sdk, s, aligned, apk); err != nil {
		return "", "", err
	}
	proto := filepath.Join(b.work, "proto.apk")
	if err := t.link(p, sdk, b, true, proto); err != nil {
		return "", "", err
	}
	aab = filepath.Join(out, name+".aab")
	_ = os.Remove(aab)
	if err := writeAAB(aab, proto, b.dexes, b.libs, b.native); err != nil {
		return "", "", err
	}
	if err := t.signAAB(sdk, s, aab); err != nil {
		return "", "", err
	}
	return apk, aab, nil
}

// unpackAAR writes an .aar's classes.jar to jar and its libraries next to
// it, and returns the libraries by ABI.
func unpackAAR(aar, jar string) (map[string]string, error) {
	r, err := zip.OpenReader(aar)
	if err != nil {
		return nil, err
	}
	defer func() { _ = r.Close() }()
	libs := map[string]string{}
	for _, f := range r.File {
		var dst string
		switch {
		case f.Name == "classes.jar":
			dst = jar
		case strings.HasPrefix(f.Name, "jni/") && strings.HasSuffix(f.Name, ".so"):
			parts := strings.Split(f.Name, "/")
			if len(parts) != 3 {
				continue
			}
			dst = filepath.Join(filepath.Dir(jar), "jni", parts[1], parts[2])
			libs[parts[1]] = dst
		default:
			continue
		}
		if err := extract(f, dst); err != nil {
			return nil, err
		}
	}
	if len(libs) == 0 {
		return nil, fmt.Errorf("%s has no native library", aar)
	}
	return libs, nil
}

func extract(f *zip.File, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	in, err := f.Open()
	if err != nil {
		return err
	}
	defer func() { _ = in.Close() }()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}

// addToZip copies the zip src to dst with files added (name in the zip:
// path on disk).
func addToZip(src, dst string, files map[string]string) error {
	r, err := zip.OpenReader(src)
	if err != nil {
		return err
	}
	defer func() { _ = r.Close() }()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	w := zip.NewWriter(out)
	for _, f := range r.File {
		if _, replaced := files[f.Name]; replaced {
			continue
		}
		if err := w.Copy(f); err != nil {
			_ = out.Close()
			return err
		}
	}
	names := make([]string, 0, len(files))
	for n := range files {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		b, err := os.ReadFile(files[n])
		if err != nil {
			_ = out.Close()
			return err
		}
		fw, err := w.CreateHeader(&zip.FileHeader{Name: n, Method: zip.Deflate})
		if err != nil {
			_ = out.Close()
			return err
		}
		if _, err := fw.Write(b); err != nil {
			_ = out.Close()
			return err
		}
	}
	if err := w.Close(); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}

// DebugKeystore returns the keystore that signs debug builds, made once
// in the user's cache directory (tern/native/android/debug.keystore).
func DebugKeystore(sdk *AndroidSDK) (string, error) {
	c, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	ks := filepath.Join(c, "tern", "native", "android", "debug.keystore")
	if isFile(ks) {
		return ks, nil
	}
	if err := os.MkdirAll(filepath.Dir(ks), 0o700); err != nil {
		return "", err
	}
	cmd := exec.Command(filepath.Join(sdk.JavaHome, "bin", "keytool"), "-genkeypair", "-keystore", ks,
		"-storepass", "android", "-keypass", "android", "-alias", "androiddebugkey", "-keyalg", "RSA",
		"-keysize", "2048", "-validity", "10000", "-dname", "CN=Android Debug,O=Android,C=US")
	cmd.Env = sdk.env()
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("keytool: %w: %s", err, out)
	}
	return ks, nil
}

// androidOrientations are screenOrientation for mobile.orientation.
var androidOrientations = map[string]string{"portrait": "portrait", "landscape": "sensorLandscape", "all": "fullUser"}

// androidManifest is the app's manifest: Tern's activity with the launch
// theme and the icon, the internet, the permissions (the device APIs',
// the modules', the app's), the modules' glue and entries, mobile.android's
// own entries, and plain HTTP when the app's server or the dev server is
// on the local network. aapt2 adds the SDK versions. icon says whether
// the resources have a launcher icon.
func (p *Project) androidManifest(icon bool) (string, error) {
	x := html.EscapeString
	c := p.Config
	grants, err := p.grants()
	if err != nil {
		return "", err
	}
	cleartext := p.Dev || strings.HasPrefix(c.Server, "http://")
	var b strings.Builder
	b.WriteString("<?xml version=\"1.0\" encoding=\"utf-8\"?>\n<!-- Generated by tern native. DO NOT EDIT. -->\n")
	fmt.Fprintf(&b, "<manifest xmlns:android=\"http://schemas.android.com/apk/res/android\"\n    package=\"%s\"\n    android:versionCode=\"%d\"\n    android:versionName=\"%s\">\n",
		x(c.ApplicationID()), c.VersionCode(), x(c.Version))
	// The internet; navigator.vibrate and navigator.onLine: normal
	// permissions, granted at install. Then those asked for at first use
	// (mobile.permissions: geolocation's and the modules'), the modules'
	// own and the app's. The camera app takes photos for <input capture>
	// without CAMERA.
	perms := []string{"android.permission.INTERNET", "android.permission.VIBRATE", "android.permission.ACCESS_NETWORK_STATE"}
	for _, g := range grants {
		perms = append(perms, g.Android...)
	}
	for _, m := range p.Modules {
		perms = append(perms, m.Describe.Android.Permissions...)
	}
	if !p.Dev {
		perms = append(perms, c.Android.Permissions...)
	}
	fcm := c.Push.Enabled && c.Android.FCM != nil && !p.Dev
	if fcm && p.firebase != nil {
		perms = append(perms, p.firebase.Manifest.Permissions...)
	}
	if p.libraries != nil {
		perms = append(perms, p.libraries.Manifest.Permissions...)
	}
	// Notifications scheduled for later: rescheduled after a reboot, and
	// exact where the app may (mobile.android.exactAlarms).
	var maxSDK32 []string
	if hasGrant(grants, "notifications") {
		perms = append(perms, "android.permission.RECEIVE_BOOT_COMPLETED")
		switch {
		case p.Dev || c.Android.ExactAlarms == "schedule":
			perms = append(perms, "android.permission.SCHEDULE_EXACT_ALARM")
		case c.Android.ExactAlarms == "use":
			// USE_EXACT_ALARM is Android 13's; before, SCHEDULE_EXACT_ALARM,
			// which Android 12 grants at install.
			perms = append(perms, "android.permission.USE_EXACT_ALARM")
			maxSDK32 = append(maxSDK32, "android.permission.SCHEDULE_EXACT_ALARM")
		}
	}
	seen := map[string]bool{}
	for _, perm := range perms {
		if !seen[perm] {
			seen[perm] = true
			fmt.Fprintf(&b, "    <uses-permission android:name=\"%s\" />\n", x(perm))
		}
	}
	for _, perm := range maxSDK32 {
		if !seen[perm] {
			fmt.Fprintf(&b, "    <uses-permission android:name=\"%s\" android:maxSdkVersion=\"32\" />\n", x(perm))
		}
	}
	var manifest, application []string
	for _, m := range p.Modules {
		manifest = append(manifest, m.Describe.Android.Manifest...)
		application = append(application, m.Describe.Android.Application...)
	}
	if p.libraries != nil {
		// The prebuilt AARs' components, meta-data and queries.
		manifest = append(manifest, p.libraries.Manifest.Manifest...)
		application = append(application, p.libraries.Manifest.Application...)
	}
	if !p.Dev {
		manifest = append(manifest, c.Android.Manifest...)
		application = append(application, c.Android.Application...)
	}
	if c.Push.Enabled {
		// UnifiedPush: the distributors the app may register with.
		manifest = append([]string{`<queries><intent><action android:name="org.unifiedpush.android.distributor.REGISTER" /></intent></queries>`}, manifest...)
	}
	var fcmApp []string
	if fcm {
		// FCM (mobile.android.fcm, firebase.go): Tern's service and the
		// libraries' components.
		m, a := fcmManifest()
		manifest = append(manifest, m...)
		fcmApp = a
		if p.firebase != nil {
			manifest = append(manifest, p.firebase.Manifest.Manifest...)
			fcmApp = append(fcmApp, p.firebase.Manifest.Application...)
		}
	}
	for _, e := range manifest {
		fmt.Fprintf(&b, "    %s\n", strings.TrimSpace(e))
	}
	fmt.Fprintf(&b, "    <application\n        android:label=\"%s\"\n        android:theme=\"@style/TernTheme\"\n        android:supportsRtl=\"true\"\n", x(c.Name))
	if icon {
		b.WriteString("        android:icon=\"@mipmap/ic_launcher\"\n")
	}
	if p.localeConfig() != "" {
		// The app's languages (res/xml/locales_config.xml).
		b.WriteString("        android:localeConfig=\"@xml/locales_config\"\n")
	}
	b.WriteString("        android:extractNativeLibs=\"true\"\n        android:enableOnBackInvokedCallback=\"true\"\n")
	fmt.Fprintf(&b, "        android:usesCleartextTraffic=\"%t\">\n", cleartext)
	if p.Dev {
		fmt.Fprintf(&b, "        <meta-data android:name=\"TernDevURL\" android:value=\"%s\" />\n", x(p.DevURL))
	}
	if a := c.Appearance; !p.Dev && (a == "dark" || a == "light") {
		// mobile.appearance, which TernActivity applies before the
		// window shows (the dev host has it from the bundle).
		fmt.Fprintf(&b, "        <meta-data android:name=\"land.tern.appearance\" android:value=\"%s\" />\n", a)
	}
	// The modules' glue, which the host makes by name (TernModules.java).
	for _, m := range p.Modules {
		if m.Describe.Android.Class != "" {
			fmt.Fprintf(&b, "        <meta-data android:name=\"land.tern.module.%s\" android:value=\"%s\" />\n", x(m.Describe.Name), x(m.Describe.Android.Class))
		}
	}
	// Notifications scheduled for later (notifications.schedule): an
	// alarm the app's own receiver turns into the notification; it sets
	// the alarms again after a reboot or an update, and exactly once the
	// user allows exact alarms. Actions run in the background through it.
	b.WriteString(`        <receiver android:name="land.tern.host.TernNotificationReceiver" android:exported="false">
            <intent-filter>
                <action android:name="android.intent.action.BOOT_COMPLETED" />
                <action android:name="android.intent.action.MY_PACKAGE_REPLACED" />
                <action android:name="android.app.action.SCHEDULE_EXACT_ALARM_PERMISSION_STATE_CHANGED" />
            </intent-filter>
        </receiver>
`)
	// navigator.share's files: served read only to the app the share
	// sheet's intent grants them to (TernFiles.java).
	fmt.Fprintf(&b, "        <provider android:name=\"land.tern.host.TernFiles\" android:authorities=\"%s.tern.files\" android:exported=\"false\" android:grantUriPermissions=\"true\" />\n", x(c.ApplicationID()))
	if c.Push.Enabled {
		// Push through UnifiedPush (mobile.push): the distributor app
		// delivers endpoints and messages to this receiver.
		b.WriteString(`        <receiver android:name="land.tern.host.TernPushReceiver" android:exported="true">
            <intent-filter>
                <action android:name="org.unifiedpush.android.connector.NEW_ENDPOINT" />
                <action android:name="org.unifiedpush.android.connector.REGISTRATION_FAILED" />
                <action android:name="org.unifiedpush.android.connector.UNREGISTERED" />
                <action android:name="org.unifiedpush.android.connector.MESSAGE" />
            </intent-filter>
        </receiver>
        <meta-data android:name="TernPush" android:value="true" />
`)
	}
	for _, e := range fcmApp {
		fmt.Fprintf(&b, "        %s\n", strings.TrimSpace(e))
	}
	for _, e := range application {
		fmt.Fprintf(&b, "        %s\n", strings.TrimSpace(e))
	}
	o := c.Orientation
	if o == "" {
		o = "portrait"
	}
	// Deep links (mobile.scheme, mobile.links) come to the running
	// activity (onNewIntent) rather than a new one on another app's task.
	launch := ""
	var filters strings.Builder
	if schemes := c.URLSchemes(); len(schemes) > 0 {
		filters.WriteString(`            <intent-filter>
                <action android:name="android.intent.action.VIEW" />
                <category android:name="android.intent.category.DEFAULT" />
                <category android:name="android.intent.category.BROWSABLE" />
`)
		for _, s := range schemes {
			fmt.Fprintf(&filters, "                <data android:scheme=\"%s\" />\n", x(s))
		}
		filters.WriteString("            </intent-filter>\n")
	}
	if len(c.Links) > 0 && !p.Dev {
		// App Links: Android checks each domain's assetlinks.json.
		filters.WriteString(`            <intent-filter android:autoVerify="true">
                <action android:name="android.intent.action.VIEW" />
                <category android:name="android.intent.category.DEFAULT" />
                <category android:name="android.intent.category.BROWSABLE" />
                <data android:scheme="https" />
`)
		for _, d := range c.Links {
			fmt.Fprintf(&filters, "                <data android:host=\"%s\" />\n", x(d))
		}
		filters.WriteString("            </intent-filter>\n")
	}
	if filters.Len() > 0 {
		launch = "\n            android:launchMode=\"singleTask\""
	}
	fmt.Fprintf(&b, `        <activity
            android:name="land.tern.host.TernActivity"
            android:exported="true"%s
            android:screenOrientation="%s"
            android:windowSoftInputMode="adjustResize"
            android:configChanges="uiMode|orientation|screenSize|screenLayout|smallestScreenSize|keyboard|keyboardHidden|navigation|density|fontScale|locale|layoutDirection">
            <intent-filter>
                <action android:name="android.intent.action.MAIN" />
                <category android:name="android.intent.category.LAUNCHER" />
            </intent-filter>
%s        </activity>
    </application>
</manifest>
`, launch, androidOrientations[o], filters.String())
	return b.String(), nil
}

// hostOS is GOOS for go list in a project for target (GOARCH is arm64
// for both).
func hostOS(t Target) string {
	if t.Android {
		return "android"
	}
	return "ios"
}

// hasGrant reports whether the app declares the permission name.
func hasGrant(grants []grant, name string) bool {
	for _, g := range grants {
		if g.Name == name {
			return true
		}
	}
	return false
}
