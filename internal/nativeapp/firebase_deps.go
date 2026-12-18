package nativeapp

import (
	"archive/zip"
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// The Firebase libraries of builds with mobile.android.fcm: the client of
// Firebase Cloud Messaging and what it needs at run time, pinned in
// firebase.lock by coordinate, size and SHA-256. tern native downloads
// them once, the first time an app with FCM builds, into the user's cache
// directory (tern/native/android/<FirebaseRoot>), and checks every file's
// hash before each build uses it; a file that doesn't match is downloaded
// again, and a download that doesn't match is an error. Apps without FCM
// download nothing.

// FirebaseRoot is the library the pinned set is resolved from.
const FirebaseRoot = "com.google.firebase:firebase-messaging:26.0.3"

// FirebaseRepos are the repositories the libraries come from: Google's
// Maven repository, then Maven Central. Nothing else is downloaded.
var FirebaseRepos = []string{"https://dl.google.com/android/maven2/", "https://repo1.maven.org/maven2/"}

//go:embed firebase.lock
var firebaseLock string

// pinnedArtifact is one line of firebase.lock.
type pinnedArtifact struct {
	Coord mavenCoord
	// Ext is the file's kind: aar or jar.
	Ext    string
	Size   int64
	SHA256 string
	// Repo is one of FirebaseRepos.
	Repo string
}

// File is the artifact's file name, as in the repository.
func (a pinnedArtifact) File() string { return a.Coord.Artifact + "-" + a.Coord.Version + "." + a.Ext }

// URL is where the file is downloaded from.
func (a pinnedArtifact) URL() string { return a.Repo + a.Coord.path() + a.File() }

// String is the artifact's line in firebase.lock.
func (a pinnedArtifact) String() string {
	return fmt.Sprintf("%s %s %d %s %s", a.Coord, a.Ext, a.Size, a.SHA256, a.Repo)
}

// parseLock reads firebase.lock: a line per file, "group:artifact:version
// ext size sha256 repo"; # starts a comment.
func parseLock(s string) ([]pinnedArtifact, error) {
	var out []pinnedArtifact
	sc := bufio.NewScanner(strings.NewReader(s))
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(sc.Text())
		if i := strings.IndexByte(line, '#'); i >= 0 {
			line = strings.TrimSpace(line[:i])
		}
		if line == "" {
			continue
		}
		f := strings.Fields(line)
		if len(f) != 5 {
			return nil, fmt.Errorf("firebase.lock:%d: want coordinate, ext, size, sha256 and repository", n)
		}
		c, err := parseCoord(f[0])
		if err != nil {
			return nil, fmt.Errorf("firebase.lock:%d: %w", n, err)
		}
		size, err := strconv.ParseInt(f[2], 10, 64)
		if err != nil || size <= 0 {
			return nil, fmt.Errorf("firebase.lock:%d: size %q", n, f[2])
		}
		if f[1] != "aar" && f[1] != "jar" {
			return nil, fmt.Errorf("firebase.lock:%d: ext %q: use aar or jar", n, f[1])
		}
		if b, err := hex.DecodeString(f[3]); err != nil || len(b) != sha256.Size {
			return nil, fmt.Errorf("firebase.lock:%d: %q isn't a SHA-256", n, f[3])
		}
		known := false
		for _, r := range FirebaseRepos {
			known = known || f[4] == r
		}
		if !known {
			return nil, fmt.Errorf("firebase.lock:%d: repository %s isn't Google's Maven repository or Maven Central", n, f[4])
		}
		out = append(out, pinnedArtifact{Coord: c, Ext: f[1], Size: size, SHA256: f[3], Repo: f[4]})
	}
	if len(out) == 0 {
		return nil, errors.New("firebase.lock lists no libraries")
	}
	return out, nil
}

// FirebaseLibraries are the pinned libraries.
func FirebaseLibraries() ([]pinnedArtifact, error) { return parseLock(firebaseLock) }

// FirebaseCacheDir is where the libraries are kept:
// <user cache>/tern/native/android/firebase-messaging-26.0.3.
func FirebaseCacheDir() (string, error) {
	c, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	root, _ := parseCoord(FirebaseRoot)
	return filepath.Join(c, "tern", "native", "android", root.Artifact+"-"+root.Version), nil
}

// fileSHA256 is a file's SHA-256, hex.
func pinFileSHA256(path string) (string, int64, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", 0, err
	}
	defer func() { _ = f.Close() }()
	h := sha256.New()
	n, err := io.Copy(h, f)
	if err != nil {
		return "", 0, err
	}
	return hex.EncodeToString(h.Sum(nil)), n, nil
}

// verified reports whether dir holds a's file with its size and hash.
func (a pinnedArtifact) verified(dir string) bool {
	sum, n, err := pinFileSHA256(filepath.Join(dir, a.File()))
	return err == nil && n == a.Size && sum == a.SHA256
}

// fetchPinned makes sure dir holds every artifact, checked against its
// pin, downloading those it lacks with hc, and returns their paths. A
// download is written to a temporary file and kept only if its size and
// hash match.
func fetchPinned(ctx context.Context, hc *http.Client, dir string, arts []pinnedArtifact, log io.Writer) ([]string, error) {
	var missing []pinnedArtifact
	var total int64
	for _, a := range arts {
		if !a.verified(dir) {
			missing = append(missing, a)
			total += a.Size
		}
	}
	if len(missing) > 0 {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, err
		}
		if log != nil {
			_, _ = fmt.Fprintf(log, "Downloading the Firebase Cloud Messaging libraries (%d files, %.1f MB) into %s\n", len(missing), float64(total)/1e6, dir)
		}
		for _, a := range missing {
			if err := download(ctx, hc, a, dir); err != nil {
				return nil, fmt.Errorf("FCM (mobile.android.fcm) needs the Firebase libraries, which are downloaded once into %s: %w", dir, err)
			}
		}
	}
	paths := make([]string, len(arts))
	for i, a := range arts {
		paths[i] = filepath.Join(dir, a.File())
	}
	return paths, nil
}

func download(ctx context.Context, hc *http.Client, a pinnedArtifact, dir string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, a.URL(), nil)
	if err != nil {
		return err
	}
	res, err := doRetry(hc, req)
	if err != nil {
		return fmt.Errorf("downloading %s: %w (connect to the internet and build again)", a.Coord, err)
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("downloading %s: %s answered %s", a.Coord, a.URL(), res.Status)
	}
	tmp, err := os.CreateTemp(dir, ".download-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(tmp, h), io.LimitReader(res.Body, a.Size+1))
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return fmt.Errorf("downloading %s: %w", a.Coord, err)
	}
	if sum := hex.EncodeToString(h.Sum(nil)); n != a.Size || sum != a.SHA256 {
		return fmt.Errorf("%s from %s isn't the pinned file (%d bytes, SHA-256 %s; pinned: %d bytes, %s)", a.Coord, a.URL(), n, sum, a.Size, a.SHA256)
	}
	return os.Rename(tmp.Name(), filepath.Join(dir, a.File()))
}

// FirebaseHTTP is the client that downloads the libraries.
func FirebaseHTTP() *http.Client { return &http.Client{Timeout: 5 * time.Minute} }

// firebaseLeftOut are libraries of the resolved tree that builds don't
// take, by group:artifact, with the reason. Besides these, fcmpin leaves
// out a -jvm library whose -android twin is in the tree (Gradle picks the
// Android variant of such Kotlin Multiplatform libraries; both hold the
// same classes) and libraries with no classes and no resources (Maven's
// stand-ins for Kotlin Multiplatform roots).
var firebaseLeftOut = map[string]string{
	"com.google.android.datatransport:transport-runtime":     "sends FCM's delivery metrics to BigQuery (Firelog), which is off unless the app turns on delivery_metrics_exported_to_big_query_enabled; without it FCM's optional TransportFactory is absent",
	"com.google.android.datatransport:transport-backend-cct": "the transport runtime's backend",
	"com.google.firebase:firebase-encoders-json":             "used only by the transport backend",
}

// firebaseClassesOnly are libraries whose classes builds take but not
// their manifest: firebase-datatransport's TransportBackend qualifies an
// optional dependency of FCM's registrar, which loads the class, while
// its registrar would need the transport runtime left out above.
var firebaseClassesOnly = map[string]bool{
	"com.google.firebase:firebase-datatransport": true,
}

// PinFirebase resolves FirebaseRoot's runtime dependencies, downloads
// each library into dir and returns firebase.lock's text, with the
// libraries left out as comments. Only the maintainers' fcmpin runs it.
func PinFirebase(ctx context.Context, hc *http.Client, dir string) (string, error) {
	root, _ := parseCoord(FirebaseRoot)
	tree, pomBytes, err := resolveMaven(ctx, FirebaseRepos, hc, root)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	android := map[string]bool{}
	for _, a := range tree {
		if base, ok := strings.CutSuffix(a.Coord.Artifact, "-android"); ok {
			android[a.Coord.Group+":"+base] = true
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# The runtime dependencies of %s, resolved by\n# `go run ./internal/nativeapp/fcmpin` (highest version per group:artifact).\n# coordinate ext size sha256 repository\n", FirebaseRoot)
	var left []string
	var total int64
	for _, a := range tree {
		if a.Packaging == "pom" {
			continue
		}
		if why, ok := firebaseLeftOut[a.Coord.ga()]; ok {
			left = append(left, fmt.Sprintf("#   %s: %s", a.Coord, why))
			continue
		}
		if base, ok := strings.CutSuffix(a.Coord.Artifact, "-jvm"); ok && android[a.Coord.Group+":"+base] {
			left = append(left, fmt.Sprintf("#   %s: %s-android has its classes", a.Coord, base))
			continue
		}
		ext := "jar"
		if a.Packaging == "aar" {
			ext = "aar"
		}
		p := pinnedArtifact{Coord: a.Coord, Ext: ext, Repo: a.Repo}
		path := filepath.Join(dir, p.File())
		if err := downloadUnpinned(ctx, hc, p.URL(), path); err != nil {
			return "", err
		}
		if empty, err := emptyLibrary(path, ext); err != nil {
			return "", err
		} else if empty {
			_ = os.Remove(path)
			left = append(left, fmt.Sprintf("#   %s: no classes and no resources", a.Coord))
			continue
		}
		p.SHA256, p.Size, err = pinFileSHA256(path)
		if err != nil {
			return "", err
		}
		total += p.Size
		b.WriteString(p.String() + "\n")
	}
	if len(left) > 0 {
		b.WriteString("# Left out:\n" + strings.Join(left, "\n") + "\n")
	}
	fmt.Fprintf(&b, "# %d bytes of libraries; %d bytes of POMs read to resolve them.\n", total, pomBytes)
	return b.String(), nil
}

// emptyLibrary reports whether a jar or an aar has no classes, no
// resources and no manifest entries.
func emptyLibrary(path, ext string) (bool, error) {
	r, err := zip.OpenReader(path)
	if err != nil {
		return false, err
	}
	defer func() { _ = r.Close() }()
	if ext == "jar" {
		return !zipHasClasses(&r.Reader), nil
	}
	for _, f := range r.File {
		switch {
		case strings.HasPrefix(f.Name, "res/") && !strings.HasSuffix(f.Name, "/"):
			return false, nil
		case f.Name == "AndroidManifest.xml":
			b, err := readZipFile(f, 1<<20)
			if err != nil {
				return false, err
			}
			if bytes.Contains(b, []byte("<application")) || bytes.Contains(b, []byte("<uses-permission")) {
				return false, nil
			}
		case f.Name == "classes.jar":
			b, err := readZipFile(f, 64<<20)
			if err != nil {
				return false, err
			}
			zr, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
			if err != nil {
				return false, err
			}
			if zipHasClasses(zr) {
				return false, nil
			}
		}
	}
	return true, nil
}

func zipHasClasses(r *zip.Reader) bool {
	for _, f := range r.File {
		if strings.HasSuffix(f.Name, ".class") && !strings.HasSuffix(f.Name, "module-info.class") {
			return true
		}
	}
	return false
}

func readZipFile(f *zip.File, max int64) ([]byte, error) {
	if f.UncompressedSize64 > uint64(max) {
		return nil, fmt.Errorf("%s is larger than %d bytes", f.Name, max)
	}
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer func() { _ = rc.Close() }()
	return io.ReadAll(io.LimitReader(rc, max))
}

func downloadUnpinned(ctx context.Context, hc *http.Client, url, dst string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	res, err := doRetry(hc, req)
	if err != nil {
		return err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: %s", url, res.Status)
	}
	f, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(f, io.LimitReader(res.Body, 64<<20)); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}
