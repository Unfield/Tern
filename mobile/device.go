package mobile

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/textproto"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"unicode/utf16"

	"github.com/Unfield/Tern/internal/layout"
)

// The web's device APIs (ADR 0035, milestone 2): what @ternkit/tern/native
// implements as navigator.geolocation, navigator.clipboard,
// navigator.share, <input type="file">, localStorage and sessionStorage,
// navigator.onLine and language, and matchMedia.
//
// Two kinds of calls reach Go:
//
//   - Requests the host answers, later: the renderer records operation 21
//     (id, api, JSON arguments), which becomes a device patch; the host
//     does what it asks with the platform's API (Core Location, the share
//     sheet, a photo picker, …) and answers through App.Answer (Bridge.Answer)
//     with JSON, {"value": …} or {"error": name, "message": …, "code": n}.
//     The answer waits for Tick like a timer, and settles the app's promise.
//     A watch (geo.watch) answers again until the app stops it (geo.stop).
//   - Calls Go answers at once, through the host function: storage, the
//     bytes of a picked file, the phone's languages and network, and media
//     queries.
//
// Device patches (Patch.Title is the API, Patch.Arg its arguments, Patch.N
// the request's id):
//
//	geo.get    {high, maxAge}         one position
//	geo.watch  {high}                 positions until geo.stop
//	geo.stop                          stop watch N (no answer)
//	clip.write {text}                 put text on the pasteboard
//	clip.read                         {"value": text}
//	share      {title, text, url, files}
//	                                  the share sheet; AbortError if dismissed.
//	                                  files are [{path, name, type}], written
//	                                  by "file", "share" (below)
//	file.pick  {accept, multiple, capture, labels, anchor: node ids to show the menu from, nearest first}
//	                                  {"value": [{path, name, type, size, lastModified}]};
//	                                  [] when the user cancels
//	passkey.create  PublicKeyCredentialCreationOptionsJSON
//	passkey.get     PublicKeyCredentialRequestOptionsJSON
//	                                  the platform's passkey sheet;
//	                                  {"value": the credential's JSON, as
//	                                  PublicKeyCredential.toJSON()}, or
//	                                  NotAllowedError (canceled, or no
//	                                  passkey), InvalidStateError (one of
//	                                  excludeCredentials is on the phone),
//	                                  SecurityError (the app isn't
//	                                  associated with the domain)
//
// A position is {"value": {"coords": {latitude, longitude, accuracy,
// altitude, altitudeAccuracy, heading, speed}, "timestamp": ms}}; an error
// {"error": "GeolocationPositionError", "code": 1 (denied), 2 (unavailable)
// or 3 (timeout), "message": …}.

// deviceEvent is the kind of a hostEvent that answers a device request.
const deviceEvent = "device"

// Answer delivers the host's answer to device request id (JSON, see
// above), at the next Tick. Picked files' paths become readable by the
// app (File.arrayBuffer, FormData uploads); no other file is.
func (a *App) Answer(id int, answer string) { a.rt.answer(id, answer) }

func (r *runtime) answer(id int, answer string) {
	if r.answerNative(id, answer) {
		return // a module's call of its glue (modules.go)
	}
	var picked struct {
		Value []struct {
			Path string `json:"path"`
		} `json:"value"`
	}
	if strings.Contains(answer, `"path"`) && json.Unmarshal([]byte(answer), &picked) == nil {
		r.mu.Lock()
		for _, f := range picked.Value {
			if f.Path != "" {
				r.files[filepath.Clean(f.Path)] = true
			}
		}
		r.mu.Unlock()
	}
	r.push(hostEvent{Kind: deviceEvent, ID: id, Body: answer})
}

// SetOnline tells the app whether the phone has a network: navigator.onLine,
// and the online or offline event at the next Tick if it changed.
func (a *App) SetOnline(online bool) {
	if a.rt.env.online() == online {
		return
	}
	a.rt.env.setOnline(online)
	a.rt.push(hostEvent{Kind: "online", Body: fmt.Sprint(online)})
}

// env is what navigator and matchMedia tell about the phone. A Bridge
// keeps one across reloads.
type env struct {
	mu        sync.Mutex
	languages []string
	locale    string
	// app is the app's own language (setLocale, language.go), "" for
	// the phone's.
	app     string
	offline bool
	reduced bool
	// notifications is Notification.permission (notify.go).
	notifications string
	// passkeys: the host can make and use passkeys (navigator.credentials).
	passkeys bool
	// desktop: a Mac (Options.Desktop).
	desktop bool
	// device: what the host said of the device (Options.Device).
	device Device
}

// Device is the device the app runs on, as deviceInfo() in
// @ternkit/tern/device returns it. The host fills it in (Bridge.
// SetDevice); empty fields are unknown.
type Device struct {
	// Platform is ios, android or mac.
	Platform string `json:"platform"`
	// Model is the model's readable name, such as "iPhone 15 Pro" or
	// "Google Pixel 8" (iOS: the machine identifier, such as iPhone16,1,
	// when it isn't in the host's table).
	Model string `json:"model"`
	// SystemName and SystemVersion are the system's, such as "iOS" and
	// "18.2".
	SystemName    string `json:"systemName"`
	SystemVersion string `json:"systemVersion"`
	// AppVersion and AppBuild are the app's (CFBundleShortVersionString
	// and CFBundleVersion, versionName and versionCode).
	AppVersion string `json:"appVersion,omitempty"`
	AppBuild   string `json:"appBuild,omitempty"`
}

func (e *env) online() bool {
	if e == nil {
		return true
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	return !e.offline
}

func (e *env) setOnline(on bool) {
	e.mu.Lock()
	e.offline = !on
	e.mu.Unlock()
}

func (e *env) json() string {
	langs := []string{"en-US"}
	online, passkeys := true, false
	locale := ""
	if e != nil {
		e.mu.Lock()
		if len(e.languages) > 0 {
			langs = e.languages
		}
		langs = withFirst(e.app, langs)
		online, passkeys, locale = !e.offline, e.passkeys, appLocale(e.app, e.locale)
		e.mu.Unlock()
	}
	m := map[string]any{"languages": langs, "online": online, "passkeys": passkeys}
	if e != nil && e.device.Platform != "" {
		m["device"] = e.device
	}
	if e != nil && e.desktop {
		// navigator.platform: a Mac's, so that ⌘ is the shortcut key
		// (hotkey's mod).
		m["platform"] = "MacIntel"
	}
	if locale != "" {
		m["locale"] = locale
	}
	if tz := timeZoneName(); tz != "" {
		m["timeZone"] = tz
	}
	b, _ := json.Marshal(m)
	return string(b)
}

// deviceCall is the host function's device calls: what Go answers at once.
//
//	"storage", area, op, key, value   localStorage ("local") and
//	                                  sessionStorage ("session"): get, set
//	                                  (false: over the quota), remove,
//	                                  clear, key (by index), length
//	"file", op, path                  a picked file: "read" (base64) or
//	                                  "text" (UTF-8)
//	"file", "share", name, src, data  a file for navigator.share: a picked
//	                                  file (src) copied, or base64 data
//	                                  written, under name; returns its path
//	"env"                             {"languages": [...], "online": bool, "passkeys": bool,
//	                                  "locale": tag, "timeZone": IANA name,
//	                                  "device": Device}
//	"language", tag                   makes tag the app's language ("" the
//	                                  phone's, language.go); returns "env"'s
//	"media", query                    whether a media query matches
//	"notify", "permission"            Notification.permission (notify.go)
//	"crash", "list"                   the pending crash reports, as JSON (crash.go)
//	"crash", "remove", id             deletes a crash report
func (r *runtime) deviceCall(kind string, args []any) (any, bool, error) {
	switch kind {
	case "crash":
		dir := CrashDir(r.dataDir)
		op, _ := arg(args, 1).(string)
		if op == "remove" {
			id, _ := arg(args, 2).(string)
			return nil, true, RemoveCrash(dir, id)
		}
		rs, err := PendingCrashes(dir)
		if rs == nil {
			rs = []CrashReport{}
		}
		b, _ := json.Marshal(rs)
		return string(b), true, err
	case "storage":
		area, _ := arg(args, 1).(string)
		op, _ := arg(args, 2).(string)
		s := r.session
		if area == "local" {
			s = r.local
		}
		if s == nil {
			return nil, true, errors.New("__tern_host storage: no storage")
		}
		v, err := s.call(op, arg(args, 3), arg(args, 4))
		return v, true, err
	case "file":
		op, _ := arg(args, 1).(string)
		if op == "share" {
			name, _ := arg(args, 2).(string)
			src, _ := arg(args, 3).(string)
			data, _ := arg(args, 4).(string)
			v, err := r.shareFile(name, src, data)
			return v, true, err
		}
		path, _ := arg(args, 2).(string)
		v, err := r.readFile(op, path)
		return v, true, err
	case "env":
		return r.env.json(), true, nil
	case "language":
		tag, _ := arg(args, 1).(string)
		if err := r.setAppLanguage(tag); err != nil {
			return nil, true, err
		}
		return r.env.json(), true, nil
	case "media":
		q, _ := arg(args, 1).(string)
		if r.media == nil {
			return false, true, nil
		}
		return r.media(q), true, nil
	case "notify":
		return r.env.notificationState(), true, nil
	}
	return nil, false, nil
}

// maxFile bounds a picked file the app reads into memory: a photo is a
// few megabytes, a video can be gigabytes.
const maxFile = 64 << 20

// readFile reads a picked file for the app: op "read" is base64, "text"
// the bytes as a string.
func (r *runtime) readFile(op, path string) (string, error) {
	path = filepath.Clean(path)
	r.mu.Lock()
	ok := r.files[path]
	r.mu.Unlock()
	if !ok {
		return "", fmt.Errorf("file %s: not a file the user picked", filepath.Base(path))
	}
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close() }()
	b, err := io.ReadAll(io.LimitReader(f, maxFile+1))
	if err != nil {
		return "", err
	}
	if len(b) > maxFile {
		return "", fmt.Errorf("file %s: larger than %d MB, too large to read into memory", filepath.Base(path), maxFile>>20)
	}
	if op == "text" {
		return string(b), nil
	}
	return base64.StdEncoding.EncodeToString(b), nil
}

// Sharing files. navigator.share hands the share sheet files on disk,
// each under its own name: a picked file is copied, a file made in
// memory written, into a directory of its own under the share directory,
// which the next launch empties (another app may still be reading a file
// when the share sheet closes). On Android, the host's content provider
// serves only this directory.

var (
	shareMu    sync.Mutex
	shareSeq   int
	shareClean = map[string]bool{}
)

// shareDir is where shared files go: tern-share next to the page cache
// (both hosts give <caches>/tern-pages), else the temporary directory.
func (r *runtime) shareDir() string {
	if r.cacheDir != "" {
		return filepath.Join(filepath.Dir(filepath.Clean(r.cacheDir)), "tern-share")
	}
	return filepath.Join(os.TempDir(), "tern-share")
}

// shareName is a file name that is safe on disk and keeps the name's
// extension, which the receiving app goes by.
func shareName(name string) string {
	name = filepath.Base(strings.ReplaceAll(name, "\\", "/"))
	name = strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f || strings.ContainsRune(`/:*?"<>|`, r) {
			return '_'
		}
		return r
	}, name)
	if name == "." || name == ".." || strings.Trim(name, ". ") == "" {
		name = "file"
	}
	if len(name) > 200 {
		ext := filepath.Ext(name)
		if len(ext) > 20 {
			ext = ""
		}
		name = name[:200-len(ext)] + ext
	}
	return name
}

// shareFile writes a file for the share sheet and returns its path: src,
// a file the user picked, copied, or data (base64) written.
func (r *runtime) shareFile(name, src, data string) (string, error) {
	var in io.Reader
	if src != "" {
		src = filepath.Clean(src)
		r.mu.Lock()
		ok := r.files[src]
		r.mu.Unlock()
		if !ok {
			return "", fmt.Errorf("file %s: not a file the user picked", filepath.Base(src))
		}
		f, err := os.Open(src)
		if err != nil {
			return "", err
		}
		defer func() { _ = f.Close() }()
		in = f
	} else {
		b, err := base64.StdEncoding.DecodeString(data)
		if err != nil {
			return "", fmt.Errorf("file %s: %w", name, err)
		}
		in = strings.NewReader(string(b))
	}
	root := r.shareDir()
	shareMu.Lock()
	if !shareClean[root] {
		// What earlier runs shared.
		shareClean[root] = true
		_ = os.RemoveAll(root)
	}
	shareSeq++
	dir := filepath.Join(root, fmt.Sprint(shareSeq))
	shareMu.Unlock()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	path := filepath.Join(dir, shareName(name))
	out, err := os.Create(path)
	if err != nil {
		return "", err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return "", err
	}
	if err := out.Close(); err != nil {
		return "", err
	}
	r.mu.Lock()
	r.files[path] = true // the app may read what it shared
	r.mu.Unlock()
	return path, nil
}

// matchMedia is window.matchMedia: the app's screen, the phone's dark mode
// (whether or not the app has dark styles, as in a browser) and reduced
// motion.
func (a *App) matchMedia(q string) bool {
	return layout.MatchMedia(q, a.media(a.prefersDark()))
}

// media is what the app's media queries match, dark or light.
func (a *App) media(dark bool) layout.Media {
	return layout.Media{Width: a.width, Height: a.height, Dark: dark, ReducedMotion: a.opts.ReducedMotion,
		MoreContrast: a.opts.MoreContrast, TextScale: a.opts.TextScale, Pointer: a.opts.Desktop}
}

// Storage.

// storageQuota is how much a storage area holds, as browsers count it:
// 5 million UTF-16 code units of keys and values.
const storageQuota = 5_000_000

// store is a storage area: localStorage, which a file keeps, or
// sessionStorage, which lives as long as the process.
type store struct {
	mu   sync.Mutex
	path string // "" keeps it in memory
	keys []string
	vals map[string]string
	size int
	err  error // the last write's, for the log
	// A change marks the store dirty; persist writes it after the app's
	// JavaScript ran (one write for a loop of setItem), in the
	// background, the newest snapshot last.
	dirty   bool
	gen     int
	written int
	wmu     sync.Mutex
	writes  sync.WaitGroup
}

var (
	storesMu sync.Mutex
	stores   = map[string]*store{}
	// sessionStore is sessionStorage: one per process, as an app has one
	// window; it outlives a reload in tern native dev, as a tab's does.
	sessionStore = &store{vals: map[string]string{}}
)

// localStore returns localStorage kept in dir (in memory if dir is "").
// Apps that share dir share it, as pages of one origin do.
func localStore(dir string) *store {
	path := ""
	if dir != "" {
		path = filepath.Join(dir, "localStorage.json")
	}
	storesMu.Lock()
	defer storesMu.Unlock()
	if s := stores[path]; s != nil {
		return s
	}
	s := &store{path: path, vals: map[string]string{}}
	if path != "" {
		if b, err := os.ReadFile(path); err == nil {
			var pairs [][2]string
			if json.Unmarshal(b, &pairs) == nil {
				for _, p := range pairs {
					s.put(p[0], p[1])
				}
			}
		}
	}
	stores[path] = s
	return s
}

func units(s string) int { return len(utf16.Encode([]rune(s))) }

func (s *store) put(k, v string) {
	if old, ok := s.vals[k]; ok {
		s.size -= units(k) + units(old)
	} else {
		s.keys = append(s.keys, k)
	}
	s.vals[k] = v
	s.size += units(k) + units(v)
}

func (s *store) call(op string, a, b any) (any, error) {
	key := func(v any) string {
		if v == nil {
			return "null"
		}
		if x, ok := v.(string); ok {
			return x
		}
		return fmt.Sprint(v)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	switch op {
	case "get":
		v, ok := s.vals[key(a)]
		if !ok {
			return nil, nil
		}
		return v, nil
	case "set":
		k, v := key(a), key(b)
		if old, ok := s.vals[k]; ok && old == v {
			return true, nil
		}
		grow := units(k) + units(v)
		if old, ok := s.vals[k]; ok {
			grow -= units(k) + units(old)
		}
		if s.size+grow > storageQuota {
			return false, nil
		}
		s.put(k, v)
		s.dirty = true
		return true, nil
	case "remove":
		k := key(a)
		old, ok := s.vals[k]
		if !ok {
			return nil, nil
		}
		delete(s.vals, k)
		s.size -= units(k) + units(old)
		for i, x := range s.keys {
			if x == k {
				s.keys = append(s.keys[:i], s.keys[i+1:]...)
				break
			}
		}
		s.dirty = true
		return nil, nil
	case "clear":
		if len(s.keys) == 0 {
			return nil, nil
		}
		s.keys, s.vals, s.size = nil, map[string]string{}, 0
		s.dirty = true
		return nil, nil
	case "key":
		i := toInt(a)
		if i < 0 || i >= len(s.keys) {
			return nil, nil
		}
		return s.keys[i], nil
	case "length":
		return len(s.keys), nil
	case "keys":
		b, _ := json.Marshal(s.keys)
		return string(b), nil
	}
	return nil, fmt.Errorf("__tern_host storage: unknown op %q", op)
}

// save writes localStorage to its file, whole and atomically, as it
// changes: a write is small, and an app can be killed at any moment.
func (s *store) persist() {
	if s == nil {
		return
	}
	s.mu.Lock()
	if !s.dirty || s.path == "" {
		s.dirty = false
		s.mu.Unlock()
		return
	}
	s.dirty = false
	pairs := make([][2]string, len(s.keys))
	for i, k := range s.keys {
		pairs[i] = [2]string{k, s.vals[k]}
	}
	b, _ := json.Marshal(pairs)
	s.gen++
	g := s.gen
	s.mu.Unlock()
	s.writes.Add(1)
	go func() {
		defer s.writes.Done()
		s.wmu.Lock()
		defer s.wmu.Unlock()
		if g < s.written {
			return
		}
		s.written = g
		err := s.write(b)
		s.mu.Lock()
		s.err = err
		s.mu.Unlock()
	}()
}

// wait waits for the writes persist started.
func (s *store) wait() {
	if s != nil {
		s.writes.Wait()
	}
}

func (s *store) write(b []byte) error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

// Uploads.

// formPart is a FormData entry of a fetch body: a string, or a file the
// user picked (Path) or one the app made (Data, base64).
type formPart struct {
	Name  string  `json:"name"`
	Value *string `json:"value"`
	File  string  `json:"filename"`
	Type  string  `json:"type"`
	Path  string  `json:"path"`
	Data  string  `json:"data"`
}

// openPicked opens a file the user picked, for an upload.
func (r *runtime) openPicked(path string) (*os.File, error) {
	path = filepath.Clean(path)
	r.mu.Lock()
	ok := r.files[path]
	r.mu.Unlock()
	if !ok {
		return nil, fmt.Errorf("fetch: %s is not a file the user picked", filepath.Base(path))
	}
	return os.Open(path)
}

// multipartBody streams parts as multipart/form-data: picked files are
// read from disk as the request is sent, so a photo is never in memory
// whole.
func (r *runtime) multipartBody(parts []formPart) (io.ReadCloser, string, error) {
	for _, p := range parts {
		if p.Path == "" {
			continue
		}
		r.mu.Lock()
		ok := r.files[filepath.Clean(p.Path)]
		r.mu.Unlock()
		if !ok {
			return nil, "", fmt.Errorf("fetch: %s is not a file the user picked", filepath.Base(p.Path))
		}
	}
	pr, pw := io.Pipe()
	mw := multipart.NewWriter(pw)
	go func() {
		err := writeParts(mw, parts)
		if err == nil {
			err = mw.Close()
		}
		_ = pw.CloseWithError(err)
	}()
	return pr, mw.FormDataContentType(), nil
}

var quoteEscaper = strings.NewReplacer("\\", "\\\\", `"`, "\\\"", "\r", "%0D", "\n", "%0A")

func writeParts(mw *multipart.Writer, parts []formPart) error {
	for _, p := range parts {
		if p.Value != nil {
			if err := mw.WriteField(p.Name, *p.Value); err != nil {
				return err
			}
			continue
		}
		h := textproto.MIMEHeader{}
		h.Set("Content-Disposition", fmt.Sprintf(`form-data; name="%s"; filename="%s"`, quoteEscaper.Replace(p.Name), quoteEscaper.Replace(p.File)))
		typ := p.Type
		if typ == "" {
			typ = "application/octet-stream"
		}
		h.Set("Content-Type", typ)
		w, err := mw.CreatePart(h)
		if err != nil {
			return err
		}
		if p.Path != "" {
			f, err := os.Open(p.Path)
			if err != nil {
				return err
			}
			_, err = io.Copy(w, f)
			_ = f.Close()
			if err != nil {
				return err
			}
			continue
		}
		b, err := base64.StdEncoding.DecodeString(p.Data)
		if err != nil {
			return err
		}
		if _, err := w.Write(b); err != nil {
			return err
		}
	}
	return nil
}
