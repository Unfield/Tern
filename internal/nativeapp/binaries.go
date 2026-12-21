package nativeapp

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/Unfield/Tern/mobile/module"
)

// Prebuilt binary libraries (docs/native/modules.md, Binary
// dependencies): a native module (module.IOS.Frameworks,
// module.Android.Libraries) or the app itself (tern.json:
// mobile.ios.frameworks, mobile.android.libraries) names .xcframeworks,
// .aars and .jars by path, or by an https URL pinned by its SHA-256, which
// tern native downloads once into the user's cache and checks on every
// build. PrepareBinaries finds them, checks that they fit the build (an
// xcframework's slice for the target, a module Swift can import; an
// AAR's native libraries for the build's ABIs), and keeps what the
// Xcode project (projectYML) and the APK (compileAndroid) take from them.

// Binary is an entry of tern.json's mobile.ios.frameworks or
// mobile.android.libraries: a path, or {"path"} or {"url", "sha256"},
// with "swift" for an xcframework's Swift files.
type Binary module.Binary

// UnmarshalJSON reads a path or an object, whose unknown keys are errors.
func (b *Binary) UnmarshalJSON(data []byte) error {
	var p string
	if json.Unmarshal(data, &p) == nil {
		*b = Binary{Path: p}
		return nil
	}
	var o struct {
		Path   string   `json:"path"`
		URL    string   `json:"url"`
		SHA256 string   `json:"sha256"`
		Swift  []string `json:"swift"`
	}
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if err := d.Decode(&o); err != nil {
		if k, ok := strings.CutPrefix(err.Error(), "json: unknown field "); ok {
			return fmt.Errorf("mobile.ios.frameworks, mobile.android.libraries: unknown key %s; a library takes path, or url and sha256, and swift", k)
		}
		return errors.New(`mobile.ios.frameworks, mobile.android.libraries: give a path, such as "libs/Fixture.xcframework", or {"url": "https://…", "sha256": "…"}`)
	}
	*b = Binary{Path: o.Path, URL: o.URL, SHA256: o.SHA256, Swift: o.Swift}
	return nil
}

// checkBinaries checks the form of tern.json's libraries.
func (c *Config) checkBinaries() error {
	for i, b := range c.IOS.Frameworks {
		if err := module.Binary(b).Check(".xcframework"); err != nil {
			return fmt.Errorf("tern.json: mobile.ios.frameworks[%d]: %w", i, err)
		}
	}
	for i, b := range c.Android.Libraries {
		if err := module.Binary(b).Check(".aar", ".jar"); err != nil {
			return fmt.Errorf("tern.json: mobile.android.libraries[%d]: %w", i, err)
		}
		if len(b.Swift) > 0 {
			return fmt.Errorf("tern.json: mobile.android.libraries[%d]: swift is for iOS frameworks", i)
		}
	}
	return nil
}

// binaryDecl is a library as a module or tern.json names it.
type binaryDecl struct {
	// owner names who declared it, for errors; dir is what its path is
	// relative to (the module's package, or the app).
	owner, dir string
	b          module.Binary
}

// binaryDecls are the libraries the build takes for its platform: the
// modules', then the app's (not in the dev host, which serves every app).
func (p *Project) binaryDecls() []binaryDecl {
	var out []binaryDecl
	for _, m := range p.Modules {
		list, key := m.Describe.IOS.Frameworks, "IOS.Frameworks"
		if p.Android {
			list, key = m.Describe.Android.Libraries, "Android.Libraries"
		}
		for i, b := range list {
			out = append(out, binaryDecl{owner: fmt.Sprintf("native module %s (%s): %s[%d]", m.Describe.Name, m.Import, key, i), dir: m.Dir, b: b})
		}
	}
	if p.Dev {
		return out
	}
	if p.Android {
		for i, b := range p.Config.Android.Libraries {
			out = append(out, binaryDecl{owner: fmt.Sprintf("tern.json: mobile.android.libraries[%d]", i), dir: p.AppDir, b: module.Binary(b)})
		}
	} else {
		for i, b := range p.Config.IOS.Frameworks {
			out = append(out, binaryDecl{owner: fmt.Sprintf("tern.json: mobile.ios.frameworks[%d]", i), dir: p.AppDir, b: module.Binary(b)})
		}
	}
	return out
}

// xcframework is an .xcframework the app links.
type xcframework struct {
	// Path is its folder; Swift are the Swift files compiled with it.
	Path  string
	Swift []string
	// Dynamic: its slice for the build is a dynamic framework, which the
	// app embeds and signs.
	Dynamic bool
}

// binaryFetcher fetches the libraries named by URL.
type binaryFetcher struct {
	ctx   context.Context
	http  *http.Client
	cache string // <user cache>/tern/native/binaries
	log   io.Writer
}

// BinaryCacheDir is where downloaded libraries are kept:
// <user cache>/tern/native/binaries.
func BinaryCacheDir() (string, error) {
	c, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(c, "tern", "native", "binaries"), nil
}

// PrepareBinaries finds the prebuilt libraries of the app and its
// modules for target, downloading those named by URL, and checks them;
// for Android it unpacks the AARs into the project. It runs after the
// modules are described and before GenerateNative, which writes their
// manifest entries.
func (p *Project) PrepareBinaries(target Target, log io.Writer) error {
	decls := p.binaryDecls()
	p.frameworks, p.libraries = nil, nil
	if len(decls) == 0 {
		return nil
	}
	cache, err := BinaryCacheDir()
	if err != nil {
		return err
	}
	f := &binaryFetcher{ctx: context.Background(), http: &http.Client{Timeout: 10 * time.Minute}, cache: cache, log: log}
	return p.prepareBinaries(f, decls, target)
}

func (p *Project) prepareBinaries(f *binaryFetcher, decls []binaryDecl, target Target) error {
	if p.Android {
		var files []androidLibFile
		for _, d := range decls {
			file, err := f.resolve(d, false)
			if err != nil {
				return err
			}
			files = append(files, androidLibFile{owner: d.owner, path: file})
		}
		abis := p.ABIs
		if len(abis) == 0 {
			abis = []string{"arm64-v8a"}
		}
		lb, err := unpackLibraries(files, filepath.Join(p.Dir, "android", "libraries"), p.Config.ApplicationID(), abis)
		if err != nil {
			return err
		}
		p.libraries = lb
		return nil
	}
	arch := "arm64"
	if !target.Device {
		arch = xcodeArch()
	}
	seen := map[string]string{}
	for _, d := range decls {
		dir, err := f.resolve(d, true)
		if err != nil {
			return err
		}
		name := filepath.Base(dir)
		if other, dup := seen[name]; dup {
			return fmt.Errorf("%s: %s is linked already, by %s", d.owner, name, other)
		}
		seen[name] = d.owner
		x := xcframework{Path: dir}
		x.Dynamic, err = checkXCFramework(dir, target.variant(), arch)
		if err != nil {
			return fmt.Errorf("%s: %w", d.owner, err)
		}
		for _, s := range d.b.Swift {
			sp := filepath.Join(filepath.Dir(dir), filepath.FromSlash(s))
			if !isFile(sp) {
				return fmt.Errorf("%s: the Swift file %s isn't there (swift is relative to the folder the .xcframework is in)", d.owner, sp)
			}
			x.Swift = append(x.Swift, sp)
		}
		p.frameworks = append(p.frameworks, x)
	}
	return nil
}

// resolve returns the library's file (an .aar or .jar) or, for iOS, its
// .xcframework folder: the path as it is, or the download.
func (f *binaryFetcher) resolve(d binaryDecl, ios bool) (string, error) {
	if d.b.Path != "" {
		file := filepath.Join(d.dir, filepath.FromSlash(d.b.Path))
		st, err := os.Stat(file)
		switch {
		case err != nil:
			return "", fmt.Errorf("%s: %s isn't there (the path is relative to %s)", d.owner, file, d.dir)
		case ios && !st.IsDir():
			return "", fmt.Errorf("%s: %s isn't a folder: an .xcframework is one, as xcodebuild -create-xcframework makes it", d.owner, file)
		case !ios && st.IsDir():
			return "", fmt.Errorf("%s: %s is a folder, not an .aar or a .jar", d.owner, file)
		}
		return file, nil
	}
	return f.fetch(d, ios)
}

// fetch downloads d's URL into the cache once, checked against its
// SHA-256, and returns the file, or for iOS the .xcframework the .zip
// holds, unpacked next to it. A file in the cache whose hash doesn't
// match is downloaded again; a download that doesn't match is an error.
func (f *binaryFetcher) fetch(d binaryDecl, ios bool) (string, error) {
	sum := strings.ToLower(d.b.SHA256)
	u, err := url.Parse(d.b.URL)
	if err != nil {
		return "", fmt.Errorf("%s: %w", d.owner, err)
	}
	name := path.Base(u.Path)
	if name == "" || name == "/" || name == "." || strings.ContainsAny(name, `\:`) {
		name = "library"
	}
	ext := strings.ToLower(path.Ext(name))
	switch {
	case ios && ext != ".zip":
		return "", fmt.Errorf("%s: the URL %s isn't a .zip: an .xcframework is downloaded as a .zip that holds it", d.owner, d.b.URL)
	case !ios && ext != ".aar" && ext != ".jar":
		return "", fmt.Errorf("%s: the URL %s isn't an .aar or a .jar", d.owner, d.b.URL)
	}
	dir := filepath.Join(f.cache, sum[:16])
	file := filepath.Join(dir, name)
	if got, _, err := pinFileSHA256(file); err != nil || got != sum {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return "", err
		}
		_ = os.RemoveAll(filepath.Join(dir, "unpacked"))
		if f.log != nil {
			_, _ = fmt.Fprintf(f.log, "Downloading %s into %s\n", d.b.URL, dir)
		}
		if err := f.download(d.b.URL, sum, file); err != nil {
			return "", fmt.Errorf("%s: %w", d.owner, err)
		}
	}
	if !ios {
		return file, nil
	}
	out := filepath.Join(dir, "unpacked")
	if !isFile(filepath.Join(dir, "unpacked.done")) {
		_ = os.RemoveAll(out)
		tmp, err := os.MkdirTemp(dir, ".unpack-*")
		if err != nil {
			return "", err
		}
		defer func() { _ = os.RemoveAll(tmp) }()
		if err := unzipSafe(file, tmp); err != nil {
			return "", fmt.Errorf("%s: %s: %w", d.owner, d.b.URL, err)
		}
		if err := os.Rename(tmp, out); err != nil {
			return "", err
		}
		if err := os.WriteFile(filepath.Join(dir, "unpacked.done"), nil, 0o644); err != nil {
			return "", err
		}
	}
	entries, err := os.ReadDir(out)
	if err != nil {
		return "", err
	}
	var found []string
	for _, e := range entries {
		if e.IsDir() && strings.HasSuffix(e.Name(), ".xcframework") {
			found = append(found, e.Name())
		}
	}
	if len(found) != 1 {
		return "", fmt.Errorf("%s: %s holds %d .xcframework folders at its top level (%s); give a .zip with one", d.owner, d.b.URL, len(found), strings.Join(found, ", "))
	}
	return filepath.Join(out, found[0]), nil
}

// maxBinary is the largest library tern native downloads.
const maxBinary = 2 << 30

func (f *binaryFetcher) download(rawURL, sum, dst string) error {
	req, err := http.NewRequestWithContext(f.ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return err
	}
	res, err := doRetry(f.http, req)
	if err != nil {
		return fmt.Errorf("downloading %s: %w (connect to the internet and build again)", rawURL, err)
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("downloading %s: the server answered %s", rawURL, res.Status)
	}
	tmp, err := os.CreateTemp(filepath.Dir(dst), ".download-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(tmp, h), io.LimitReader(res.Body, maxBinary+1))
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return fmt.Errorf("downloading %s: %w", rawURL, err)
	}
	if n > maxBinary {
		return fmt.Errorf("downloading %s: larger than %d bytes", rawURL, int64(maxBinary))
	}
	if got := hex.EncodeToString(h.Sum(nil)); got != sum {
		return fmt.Errorf("%s isn't the pinned file: its SHA-256 is %s, the pin %s; it is not used", rawURL, got, sum)
	}
	return os.Rename(tmp.Name(), dst)
}

// unzipSafe unpacks the zip src into dir: entries that would leave dir,
// and links that point out of it, are refused.
func unzipSafe(src, dir string) error {
	r, err := zip.OpenReader(src)
	if err != nil {
		return err
	}
	defer func() { _ = r.Close() }()
	for _, f := range r.File {
		name := f.Name
		if strings.HasPrefix(name, "__MACOSX/") {
			continue
		}
		clean := path.Clean(strings.TrimSuffix(name, "/"))
		if clean == "." || strings.HasPrefix(clean, "../") || clean == ".." || path.IsAbs(clean) || strings.Contains(name, `\`) {
			return fmt.Errorf("the entry %q has an unsafe path", name)
		}
		dst := filepath.Join(dir, filepath.FromSlash(clean))
		mode := f.Mode()
		switch {
		case mode.IsDir():
			if err := os.MkdirAll(dst, 0o755); err != nil {
				return err
			}
		case mode&os.ModeSymlink != 0:
			b, err := readZipFile(f, 4096)
			if err != nil {
				return err
			}
			target := string(b)
			if path.IsAbs(target) || strings.Contains(target, `\`) {
				return fmt.Errorf("the link %q points to %q, out of the archive", name, target)
			}
			if t := path.Clean(path.Join(path.Dir(clean), target)); t == ".." || strings.HasPrefix(t, "../") {
				return fmt.Errorf("the link %q points to %q, out of the archive", name, target)
			}
			if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
				return err
			}
			if err := os.Symlink(filepath.FromSlash(target), dst); err != nil {
				return err
			}
		default:
			if err := extract(f, dst); err != nil {
				return err
			}
			if mode&0o111 != 0 {
				_ = os.Chmod(dst, 0o755)
			}
		}
	}
	return nil
}

// checkXCFramework checks that the .xcframework at dir has a slice for
// the build that Swift can import, and reports whether that slice is
// dynamic. variant is the slice's platform variant (Target.variant):
// none for a device's arm64, simulator or maccatalyst for arch.
func checkXCFramework(dir, variant, arch string) (dynamic bool, err error) {
	name := filepath.Base(dir)
	b, err := os.ReadFile(filepath.Join(dir, "Info.plist"))
	if err != nil {
		return false, fmt.Errorf("%s has no Info.plist: make it with xcodebuild -create-xcframework", name)
	}
	v, err := decodePlist(b)
	if err != nil {
		return false, fmt.Errorf("%s's Info.plist: %w", name, err)
	}
	root, _ := v.(map[string]any)
	libs, _ := root["AvailableLibraries"].([]any)
	if len(libs) == 0 {
		return false, fmt.Errorf("%s's Info.plist lists no libraries (AvailableLibraries)", name)
	}
	want := "the iPhone (ios-arm64)"
	switch variant {
	case "simulator":
		want = "the iOS Simulator on " + arch + " (ios-" + arch + "-simulator)"
	case "maccatalyst":
		want = "Mac Catalyst on " + arch + " (ios-" + arch + "-maccatalyst)"
	}
	var have []string
	var lib map[string]any
	archMissing := ""
	for _, l := range libs {
		m, _ := l.(map[string]any)
		id, _ := m["LibraryIdentifier"].(string)
		platform, _ := m["SupportedPlatform"].(string)
		v, _ := m["SupportedPlatformVariant"].(string)
		have = append(have, id)
		if platform != "ios" || v != variant {
			continue
		}
		archs, _ := m["SupportedArchitectures"].([]any)
		ok := false
		var names []string
		for _, a := range archs {
			s, _ := a.(string)
			names = append(names, s)
			ok = ok || s == arch
		}
		if !ok {
			archMissing = fmt.Sprintf("; its %s slice has %s only", id, strings.Join(names, ", "))
			continue
		}
		lib = m
		break
	}
	if lib == nil {
		sort.Strings(have)
		return false, fmt.Errorf("%s has no slice for %s%s; it has %s (build the library for that target too and make the .xcframework again)", name, want, archMissing, strings.Join(have, ", "))
	}
	id, _ := lib["LibraryIdentifier"].(string)
	libPath, _ := lib["LibraryPath"].(string)
	if id == "" || libPath == "" || strings.Contains(id, "..") || strings.Contains(libPath, "..") {
		return false, fmt.Errorf("%s's Info.plist: the %s slice has no LibraryIdentifier or LibraryPath", name, want)
	}
	slice := filepath.Join(dir, filepath.FromSlash(id))
	lp := filepath.Join(slice, filepath.FromSlash(libPath))
	switch {
	case strings.HasSuffix(libPath, ".framework"):
		bin := filepath.Join(lp, strings.TrimSuffix(filepath.Base(libPath), ".framework"))
		if bp, _ := lib["BinaryPath"].(string); bp != "" && !strings.Contains(bp, "..") {
			bin = filepath.Join(slice, filepath.FromSlash(bp))
		}
		kind, err := machoKind(bin)
		if err != nil {
			return false, fmt.Errorf("%s (%s): %w", name, id, err)
		}
		if !hasFrameworkModule(lp) {
			return false, fmt.Errorf("%s (%s): %s has no module map (Modules/module.modulemap) and no Swift module (Modules/*.swiftmodule), so Swift can't import it", name, id, filepath.Base(libPath))
		}
		return kind == "dynamic", nil
	case strings.HasSuffix(libPath, ".a"):
		if _, err := machoKind(lp); err != nil {
			return false, fmt.Errorf("%s (%s): %w", name, id, err)
		}
		headers, _ := lib["HeadersPath"].(string)
		if headers == "" || !hasModuleMap(filepath.Join(slice, filepath.FromSlash(headers))) {
			return false, fmt.Errorf("%s (%s): the static library %s has no module map in its headers (Headers/module.modulemap), so Swift can't import it", name, id, libPath)
		}
		return false, nil
	case strings.HasSuffix(libPath, ".dylib"):
		return false, fmt.Errorf("%s (%s): an iOS app embeds dynamic libraries only as frameworks; make %s a .framework", name, id, libPath)
	}
	return false, fmt.Errorf("%s (%s): %s is neither a .framework nor a static library (.a)", name, id, libPath)
}

// hasFrameworkModule reports whether a framework has a module map or a
// Swift module.
func hasFrameworkModule(fw string) bool {
	if isFile(filepath.Join(fw, "Modules", "module.modulemap")) {
		return true
	}
	es, _ := os.ReadDir(filepath.Join(fw, "Modules"))
	for _, e := range es {
		if strings.HasSuffix(e.Name(), ".swiftmodule") {
			return true
		}
	}
	return false
}

// hasModuleMap reports whether a headers folder has a module.modulemap,
// at its top or in a folder of its own (as UniFFI's Headers/<name>FFI/,
// so that two libraries' maps don't collide).
func hasModuleMap(dir string) bool {
	if isFile(filepath.Join(dir, "module.modulemap")) {
		return true
	}
	es, _ := os.ReadDir(dir)
	for _, e := range es {
		if e.IsDir() && isFile(filepath.Join(dir, e.Name(), "module.modulemap")) {
			return true
		}
	}
	return false
}

// machoKind reads a library's file: "static" (an ar archive or an
// object), "dynamic" (a dylib), possibly universal.
func machoKind(file string) (string, error) {
	f, err := os.Open(file)
	if err != nil {
		return "", fmt.Errorf("its library %s isn't there", filepath.Base(file))
	}
	defer func() { _ = f.Close() }()
	head := make([]byte, 64)
	n, _ := io.ReadFull(f, head)
	head = head[:n]
	kind := func(b []byte) string {
		if bytes.HasPrefix(b, []byte("!<arch>\n")) {
			return "static"
		}
		if len(b) < 16 {
			return ""
		}
		var ft uint32
		switch {
		case bytes.Equal(b[:4], []byte{0xcf, 0xfa, 0xed, 0xfe}), bytes.Equal(b[:4], []byte{0xce, 0xfa, 0xed, 0xfe}):
			ft = binary.LittleEndian.Uint32(b[12:])
		case bytes.Equal(b[:4], []byte{0xfe, 0xed, 0xfa, 0xcf}), bytes.Equal(b[:4], []byte{0xfe, 0xed, 0xfa, 0xce}):
			ft = binary.BigEndian.Uint32(b[12:])
		default:
			return ""
		}
		switch ft {
		case 6: // MH_DYLIB
			return "dynamic"
		case 1: // MH_OBJECT
			return "static"
		}
		return ""
	}
	if len(head) >= 8 && (bytes.Equal(head[:4], []byte{0xca, 0xfe, 0xba, 0xbe}) || bytes.Equal(head[:4], []byte{0xca, 0xfe, 0xba, 0xbf})) {
		// A universal file: the first slice tells.
		var off int64
		if head[3] == 0xbe {
			if len(head) < 8+20 {
				return "", fmt.Errorf("%s: a truncated universal file", filepath.Base(file))
			}
			off = int64(binary.BigEndian.Uint32(head[8+8:]))
		} else {
			if len(head) < 8+32 {
				return "", fmt.Errorf("%s: a truncated universal file", filepath.Base(file))
			}
			off = int64(binary.BigEndian.Uint64(head[8+8:]))
		}
		b := make([]byte, 16)
		n, _ := f.ReadAt(b, off)
		if k := kind(b[:n]); k != "" {
			return k, nil
		}
		return "", fmt.Errorf("%s isn't a Mach-O library", filepath.Base(file))
	}
	if k := kind(head); k != "" {
		return k, nil
	}
	return "", fmt.Errorf("%s isn't a Mach-O library or a static archive", filepath.Base(file))
}

// binariesStamp describes the prebuilt libraries PrepareBinaries found,
// by their files' paths, sizes and times, for the dev host's stamp.
func (p *Project) binariesStamp() (string, error) {
	var roots []string
	for _, f := range p.frameworks {
		roots = append(roots, f.Path)
		roots = append(roots, f.Swift...)
	}
	if lb := p.libraries; lb != nil {
		roots = append(roots, lb.Sources...)
	}
	if len(roots) == 0 {
		return "", nil
	}
	h := sha256.New()
	for _, r := range roots {
		err := filepath.WalkDir(r, func(path string, e os.DirEntry, err error) error {
			if err != nil || e.IsDir() {
				return err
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
