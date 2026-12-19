package nativeapp

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"fmt"
	"html"
	"io"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

// Builds with mobile.android.fcm (Firebase Cloud Messaging) without
// Gradle: the pinned libraries (firebase_deps.go) are unpacked into the
// project (android/firebase), their classes compiled against and dexed
// with the host, their manifests merged into the app's (the components,
// permissions and meta-data, as Gradle's manifest merger does for these),
// and their resources linked with the app's, with the R classes the
// libraries' code reads. Tern's own FCM code (mobile/android-fcm) is
// compiled only in these builds; the host finds it by name
// (TernFcmClient). Apps without mobile.android.fcm build as before.

// firebaseBuild is what a build takes from the Firebase libraries.
type firebaseBuild struct {
	// Jars are the libraries' classes, to compile against and to dex.
	Jars []string
	// Res are the AARs' res directories, linked with the app's.
	Res []string
	// RPackages are the packages whose R class the libraries' code
	// reads, which the link generates.
	RPackages []string
	// Manifest is the libraries' merged manifest entries.
	Manifest libManifest
	// Rules are the AARs' consumer ProGuard rules (proguard.txt), which
	// R8 keeps what the libraries find by reflection with.
	Rules []string
	// Key names this set of libraries, for the dex cache.
	Key string
}

// PrepareFirebase makes sure the Firebase libraries are in the user's
// cache (downloading them the first time, checked against firebase.lock)
// and unpacks them into the project for the build. It does nothing for an
// app without mobile.android.fcm or for the dev host.
func (p *Project) PrepareFirebase(log io.Writer) error {
	if !p.Android || p.Dev || p.Config.Android.FCM == nil {
		return nil
	}
	arts, err := FirebaseLibraries()
	if err != nil {
		return err
	}
	cache, err := FirebaseCacheDir()
	if err != nil {
		return err
	}
	paths, err := fetchPinned(context.Background(), FirebaseHTTP(), cache, arts, log)
	if err != nil {
		return err
	}
	fb, err := unpackFirebase(arts, paths, filepath.Join(p.Dir, "android", "firebase"), p.Config.ApplicationID())
	if err != nil {
		return err
	}
	p.firebase = fb
	return nil
}

// unpackFirebase unpacks the libraries at paths into dir: an AAR's
// classes, its jars and its resources; a jar is used where it is.
func unpackFirebase(arts []pinnedArtifact, paths []string, dir, appID string) (*firebaseBuild, error) {
	if err := os.RemoveAll(dir); err != nil {
		return nil, err
	}
	fb := &firebaseBuild{Key: lockKey()}
	var manifests [][]byte
	var packages []string
	for i, a := range arts {
		if a.Ext == "jar" {
			fb.Jars = append(fb.Jars, paths[i])
			continue
		}
		out := filepath.Join(dir, a.Coord.Group+"."+a.Coord.Artifact)
		m, jars, res, err := unpackLibraryAAR(paths[i], out)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", a.Coord, err)
		}
		fb.Jars = append(fb.Jars, jars...)
		if rules := filepath.Join(out, "proguard.txt"); isFile(rules) {
			fb.Rules = append(fb.Rules, rules)
		}
		if res != "" {
			fb.Res = append(fb.Res, res)
		}
		if pkg := manifestPackage(m); pkg != "" {
			packages = append(packages, pkg)
		}
		if !firebaseClassesOnly[a.Coord.ga()] {
			manifests = append(manifests, m)
		}
	}
	var err error
	if fb.Manifest, err = mergeLibraryManifests(manifests, appID); err != nil {
		return nil, err
	}
	if fb.RPackages, err = readsR(fb.Jars, packages); err != nil {
		return nil, err
	}
	return fb, nil
}

// lockKey is a short hash of firebase.lock.
func lockKey() string {
	sum := sha256.Sum256([]byte(firebaseLock))
	return hex.EncodeToString(sum[:8])
}

// unpackLibraryAAR writes an AAR's classes.jar, libs/*.jar, res/ and
// proguard.txt into out, and returns its manifest, its jars and its res directory ("" if it
// has no resources). Entries with paths that leave out are refused.
func unpackLibraryAAR(aar, out string) (manifest []byte, jars []string, res string, err error) {
	r, err := zip.OpenReader(aar)
	if err != nil {
		return nil, nil, "", err
	}
	defer func() { _ = r.Close() }()
	for _, f := range r.File {
		name := f.Name
		if strings.HasSuffix(name, "/") {
			continue
		}
		clean := path.Clean(name)
		if clean != name || strings.HasPrefix(clean, "../") || path.IsAbs(clean) || strings.Contains(clean, "\\") {
			return nil, nil, "", fmt.Errorf("the entry %q has an unsafe path", name)
		}
		switch {
		case name == "AndroidManifest.xml":
			if manifest, err = readZipFile(f, 1<<20); err != nil {
				return nil, nil, "", err
			}
		case name == "proguard.txt":
			if err := extract(f, filepath.Join(out, name)); err != nil {
				return nil, nil, "", err
			}
		case name == "classes.jar", strings.HasPrefix(name, "libs/") && strings.HasSuffix(name, ".jar") && !strings.Contains(name[5:], "/"):
			dst := filepath.Join(out, filepath.FromSlash(name))
			if err := extract(f, dst); err != nil {
				return nil, nil, "", err
			}
			jars = append(jars, dst)
		case strings.HasPrefix(name, "res/"):
			if err := extract(f, filepath.Join(out, filepath.FromSlash(name))); err != nil {
				return nil, nil, "", err
			}
			res = filepath.Join(out, "res")
		}
	}
	if manifest == nil {
		return nil, nil, "", fmt.Errorf("%s has no AndroidManifest.xml", aar)
	}
	return manifest, jars, res, nil
}

// readsR returns those of packages whose R class (pkg/R$type) the
// classes in jars use.
func readsR(jars, packages []string) ([]string, error) {
	need := map[string][]byte{}
	for _, p := range packages {
		need[p] = []byte(strings.ReplaceAll(p, ".", "/") + "/R$")
	}
	found := map[string]bool{}
	for _, j := range jars {
		r, err := zip.OpenReader(j)
		if err != nil {
			return nil, err
		}
		for _, f := range r.File {
			if !strings.HasSuffix(f.Name, ".class") || len(found) == len(need) {
				continue
			}
			b, err := readZipFile(f, 16<<20)
			if err != nil {
				_ = r.Close()
				return nil, err
			}
			for p, ref := range need {
				if !found[p] && bytes.Contains(b, ref) {
					found[p] = true
				}
			}
		}
		_ = r.Close()
	}
	var out []string
	for p := range found {
		out = append(out, p)
	}
	sort.Strings(out)
	return out, nil
}

// xnode is an element of a library's manifest.
type xnode struct {
	name  string
	attrs [][2]string // name (android:… or plain), value
	kids  []*xnode
}

const (
	androidNS = "http://schemas.android.com/apk/res/android"
	toolsNS   = "http://schemas.android.com/tools"
)

// parseManifest reads a manifest into elements; tools: attributes and
// text are dropped, and so are attributes of other namespaces.
func parseManifest(b []byte) (*xnode, error) {
	d := xml.NewDecoder(bytes.NewReader(b))
	var stack []*xnode
	var root *xnode
	for {
		t, err := d.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		switch t := t.(type) {
		case xml.StartElement:
			n := &xnode{name: t.Name.Local}
			for _, a := range t.Attr {
				switch a.Name.Space {
				case androidNS:
					n.attrs = append(n.attrs, [2]string{"android:" + a.Name.Local, a.Value})
				case "":
					n.attrs = append(n.attrs, [2]string{a.Name.Local, a.Value})
				}
			}
			if len(stack) > 0 {
				p := stack[len(stack)-1]
				p.kids = append(p.kids, n)
			} else {
				root = n
			}
			stack = append(stack, n)
		case xml.EndElement:
			stack = stack[:len(stack)-1]
		}
	}
	if root == nil || root.name != "manifest" {
		return nil, fmt.Errorf("not a manifest")
	}
	return root, nil
}

func (n *xnode) attr(name string) string {
	for _, a := range n.attrs {
		if a[0] == name {
			return a[1]
		}
	}
	return ""
}

// write writes n as XML, indented by indent.
func (n *xnode) write(b *strings.Builder, indent string) {
	b.WriteString(indent + "<" + n.name)
	for _, a := range n.attrs {
		fmt.Fprintf(b, " %s=\"%s\"", a[0], html.EscapeString(a[1]))
	}
	if len(n.kids) == 0 {
		b.WriteString(" />\n")
		return
	}
	b.WriteString(">\n")
	for _, k := range n.kids {
		k.write(b, indent+"    ")
	}
	b.WriteString(indent + "</" + n.name + ">\n")
}

func (n *xnode) String() string { return n.indented("") }

// indented is n as XML whose lines after the first are indented by
// indent and its depth.
func (n *xnode) indented(indent string) string {
	var b strings.Builder
	n.write(&b, indent)
	return strings.TrimSpace(b.String())
}

// key identifies an element for merging: its tag and android:name.
func (n *xnode) key() string { return n.name + " " + n.attr("android:name") }

// merge adds o's attributes that n lacks and o's children: an element
// with a name (meta-data) once, others (intent-filter) unless n has the
// same.
func (n *xnode) merge(o *xnode) {
	for _, a := range o.attrs {
		if n.attr(a[0]) == "" {
			n.attrs = append(n.attrs, a)
		}
	}
outer:
	for _, k := range o.kids {
		for _, have := range n.kids {
			if k.attr("android:name") != "" && have.key() == k.key() {
				have.merge(k)
				continue outer
			}
			if k.attr("android:name") == "" && have.String() == k.String() {
				continue outer
			}
		}
		n.kids = append(n.kids, k)
	}
}

// libManifest is what the libraries' manifests add to the app's.
type libManifest struct {
	// Permissions are uses-permission names.
	Permissions []string
	// Manifest are elements for <manifest> (permission, queries),
	// Application elements for <application> (activities, services,
	// receivers, providers, meta-data), as XML.
	Manifest, Application []string
}

// mergeLibraryManifests merges the libraries' manifests as Gradle's
// manifest merger does for what these libraries declare: uses-permission
// by name; permission, queries and the application's components and
// meta-data, with elements of the same tag and name merged into one (the
// service com.google.firebase.components.ComponentDiscoveryService
// collects every library's registrars). ${applicationId} is appID.
// uses-sdk and the application's own attributes aren't taken.
func mergeLibraryManifests(manifests [][]byte, appID string) (libManifest, error) {
	var out libManifest
	seenPerm := map[string]bool{}
	var top, app []*xnode
	index := map[string]*xnode{}
	add := func(list *[]*xnode, n *xnode) {
		if n.attr("android:name") == "" {
			for _, have := range *list {
				if have.String() == n.String() {
					return
				}
			}
			*list = append(*list, n)
			return
		}
		if have, ok := index[n.key()]; ok {
			have.merge(n)
			return
		}
		index[n.key()] = n
		*list = append(*list, n)
	}
	for _, b := range manifests {
		b = bytes.ReplaceAll(b, []byte("${applicationId}"), []byte(appID))
		root, err := parseManifest(b)
		if err != nil {
			return out, err
		}
		for _, n := range root.kids {
			switch n.name {
			case "uses-permission":
				if name := n.attr("android:name"); name != "" && !seenPerm[name] {
					seenPerm[name] = true
					out.Permissions = append(out.Permissions, name)
				}
			case "permission", "queries", "uses-feature":
				add(&top, n)
			case "application":
				for _, k := range n.kids {
					add(&app, k)
				}
			}
		}
	}
	// Indented for their place in the app's manifest.
	for _, n := range top {
		out.Manifest = append(out.Manifest, n.indented("    "))
	}
	for _, n := range app {
		out.Application = append(out.Application, n.indented("        "))
	}
	return out, nil
}

// manifestPackage is a manifest's package attribute.
func manifestPackage(b []byte) string {
	root, err := parseManifest(b)
	if err != nil {
		return ""
	}
	return root.attr("package")
}

// fcmManifest is what Tern adds for FCM: its messaging service, which
// takes FCM's messages and tokens from the libraries' own service (a
// higher priority), the client the host loads by name, FCM's auto-init
// off until the app subscribes, and Google Play services visible to the
// app (Android 11's package visibility), which delivers FCM.
func fcmManifest() (manifest, application []string) {
	manifest = []string{`<queries><package android:name="com.google.android.gms" /></queries>`}
	application = []string{
		`<service android:name="land.tern.host.TernFcmService" android:exported="false">
            <intent-filter>
                <action android:name="com.google.firebase.MESSAGING_EVENT" />
            </intent-filter>
        </service>`,
		`<meta-data android:name="TernFcm" android:value="land.tern.host.TernFcm" />`,
		`<meta-data android:name="firebase_messaging_auto_init_enabled" android:value="false" />`,
	}
	return manifest, application
}

// firebaseValues is the resource file FirebaseInitProvider reads the
// Firebase app from, as the Google services Gradle plugin writes it.
func firebaseValues(f *FCM) string {
	x := html.EscapeString
	return fmt.Sprintf(`<?xml version="1.0" encoding="utf-8"?>
<!-- Generated by tern native from mobile.android.fcm. DO NOT EDIT. -->
<resources>
    <string name="google_app_id" translatable="false">%s</string>
    <string name="gcm_defaultSenderId" translatable="false">%s</string>
    <string name="google_api_key" translatable="false">%s</string>
    <string name="project_id" translatable="false">%s</string>
</resources>
`, x(f.AppID), x(f.SenderID), x(f.APIKey), x(f.ProjectID))
}

// FCMSources returns Tern's FCM Java files (mobile/android-fcm).
func FCMSources(ternDir string) ([]string, error) {
	return javaFiles(filepath.Join(ternDir, "mobile", "android-fcm"))
}

// libraryResources are the res directories of the Firebase libraries and
// the prebuilt AARs, and the packages whose R class their code reads.
func (p *Project) libraryResources() (res, rpkgs []string) {
	seen := map[string]bool{}
	add := func(pkgs []string) {
		for _, r := range pkgs {
			if !seen[r] {
				seen[r] = true
				rpkgs = append(rpkgs, r)
			}
		}
	}
	if fb := p.firebase; fb != nil {
		res = append(res, fb.Res...)
		add(fb.RPackages)
	}
	if lb := p.libraries; lb != nil {
		res = append(res, lb.Res...)
		add(lb.RPackages)
	}
	return res, rpkgs
}

// linkLibraryResources compiles the app's resources and the libraries'
// (res) into b, and links them once to generate the R classes (into the
// returned directory) of the app and of the packages whose R class the
// libraries read (rpkgs), keeping the resource IDs (b.ids) for the APK's
// and the bundle's links.
func (t *Tools) linkLibraryResources(p *Project, sdk *AndroidSDK, b *androidBuild, res, rpkgs []string) (string, error) {
	env := sdk.env()
	aapt2 := sdk.Tool("aapt2")
	if err := t.runEnv(env, b.work, aapt2, "compile", "--dir", filepath.Join(p.Dir, "res"), "-o", b.res); err != nil {
		return "", err
	}
	for i, dir := range res {
		out := filepath.Join(b.work, fmt.Sprintf("library-res-%02d.zip", i))
		if err := t.runEnv(env, b.work, aapt2, "compile", "--dir", dir, "-o", out); err != nil {
			return "", err
		}
		b.libRes = append(b.libRes, out)
	}
	gen := filepath.Join(b.work, "gen")
	ids := filepath.Join(b.work, "resource-ids.txt")
	args := linkArgs(p, sdk, b, false, filepath.Join(b.work, "r.apk"))
	// --proguard: keep rules for the classes the manifest names.
	args = append(args, "--java", gen, "--emit-ids", ids, "--proguard", filepath.Join(b.work, "manifest-rules.txt"))
	if len(rpkgs) > 0 {
		args = append(args, "--extra-packages", strings.Join(rpkgs, ":"))
	}
	if err := t.runEnv(env, b.work, aapt2, args...); err != nil {
		return "", err
	}
	b.ids = ids
	return gen, nil
}

// r8Rules are Tern's own R8 rules for the Firebase libraries: shrink
// without renaming (stack traces stay readable), and the classes the
// libraries refer to that the build leaves out on purpose: the transport
// runtime (firebaseLeftOut) and androidx.core's PendingIntentCompat, which
// Play services' error resolution uses and androidx.core 1.9.0, the
// version the libraries ask for, doesn't have.
const r8Rules = `-dontobfuscate
-dontwarn com.google.android.datatransport.cct.**
-dontwarn com.google.android.datatransport.runtime.**
-dontwarn androidx.core.app.PendingIntentCompat
`

// firebaseDex shrinks the libraries' classes with R8, which build tools
// have (lib/d8.jar), to what the app's code (classes: the host, the
// modules, the app's sources and the R classes), the manifest and the
// libraries' own rules use, and returns the dex files, which d8 merges
// with the app's. The result is kept in the user's cache by its inputs,
// so a build that changes nothing the libraries see reuses it.
func (t *Tools) firebaseDex(sdk *AndroidSDK, fb *firebaseBuild, b *androidBuild, classes, goJar string) ([]string, error) {
	env := sdk.env()
	java := filepath.Join(sdk.JavaHome, "bin", "java")
	r8 := filepath.Join(sdk.BuildTools, "lib", "d8.jar")
	host := filepath.Join(b.work, "host-classes.jar")
	if err := zipDir(classes, host); err != nil {
		return nil, err
	}
	// What the app's code uses of the libraries, as keep rules.
	keep := filepath.Join(b.work, "firebase-used.txt")
	args := []string{"-cp", r8, "com.android.tools.r8.tracereferences.TraceReferences", "--keep-rules",
		"--lib", sdk.Jar, "--lib", goJar, "--source", host, "--output", keep}
	for _, j := range fb.Jars {
		args = append(args, "--target", j)
	}
	if err := t.runEnv(env, b.work, java, args...); err != nil {
		return nil, err
	}
	tern := filepath.Join(b.work, "firebase-tern.txt")
	if err := os.WriteFile(tern, []byte(r8Rules), 0o644); err != nil {
		return nil, err
	}
	rules := append([]string{keep, filepath.Join(b.work, "manifest-rules.txt"), tern}, fb.Rules...)
	h := sha256.New()
	fmt.Fprintf(h, "%s\x00%s\x00%d\x00", fb.Key, sdk.BuildTools, androidMinSDK)
	for _, r := range rules {
		c, err := os.ReadFile(r)
		if err != nil {
			return nil, err
		}
		h.Write(c)
		h.Write([]byte{0})
	}
	cache, err := FirebaseCacheDir()
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(cache, "r8-"+hex.EncodeToString(h.Sum(nil)[:8]))
	if isFile(filepath.Join(dir, "done")) {
		return dexFiles(dir)
	}
	tmp, err := os.MkdirTemp(cache, ".r8-*")
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	args = []string{"-cp", r8, "com.android.tools.r8.R8", "--release", "--dex", "--pg-compat",
		"--min-api", fmt.Sprint(androidMinSDK), "--lib", sdk.Jar, "--classpath", host, "--classpath", goJar, "--output", tmp}
	for _, r := range rules {
		args = append(args, "--pg-conf", r)
	}
	if err := t.runEnv(env, tmp, java, append(args, fb.Jars...)...); err != nil {
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(tmp, "done"), nil, 0o644); err != nil {
		return nil, err
	}
	_ = os.RemoveAll(dir)
	if err := os.Rename(tmp, dir); err != nil {
		return nil, err
	}
	return dexFiles(dir)
}

// zipDir writes the files under dir into the zip dst, by their paths
// relative to dir.
func zipDir(dir, dst string) error {
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	w := zip.NewWriter(out)
	err = filepath.WalkDir(dir, func(p string, e os.DirEntry, err error) error {
		if err != nil || e.IsDir() {
			return err
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		fw, err := w.Create(filepath.ToSlash(rel))
		if err != nil {
			return err
		}
		_, err = fw.Write(b)
		return err
	})
	if cerr := w.Close(); err == nil {
		err = cerr
	}
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	return err
}
