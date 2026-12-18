package nativeapp

import (
	"bytes"
	"crypto/sha1" //nolint:gosec // codesigning identities are named by their certificate's SHA-1
	"crypto/x509"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// iOS store builds (tern native build -release): xcodebuild archive makes
// an .xcarchive (Release, for devices, dSYMs kept), and xcodebuild
// -exportArchive with a generated ExportOptions.plist re-signs it for the
// method's distribution and writes the .ipa. Signing is automatic (a team;
// Xcode picks the certificate and profile on this Mac) or manual (a named
// identity and a provisioning profile). Before the build, Tern checks
// that the keychain has a certificate and this Mac a profile that fit,
// and says what is there when not. It never asks Apple's servers for
// anything unless -allow-provisioning-updates says so.

// IOSRelease configures an iOS store build.
type IOSRelease struct {
	// Method is the export method: app-store-connect (the default),
	// ad-hoc, development or enterprise.
	Method string
	// Identity, for manual signing, is the codesigning identity's name
	// (as security find-identity lists it) or SHA-1; Profile the
	// provisioning profile's UUID, name or file.
	Identity, Profile string
	// ExtensionProfile, for manual signing of an app with the
	// notification service extension (mobile.push), is the extension's
	// profile (for BundleID.NotificationService), as Profile.
	ExtensionProfile string
	// Unsigned archives without signing and doesn't export: a check that
	// the app archives, for CI without certificates.
	Unsigned bool
	// ProvisioningUpdates lets xcodebuild create and download
	// certificates and profiles (-allowProvisioningUpdates), which talks
	// to Apple's developer services with the account in Xcode.
	ProvisioningUpdates bool
}

// exportMethods are the export methods, by the names tern native build
// takes, as ExportOptions.plist names them (Xcode 15.3's names).
var exportMethods = map[string]string{
	"app-store-connect": "app-store-connect", "app-store": "app-store-connect",
	"ad-hoc": "release-testing", "release-testing": "release-testing",
	"development": "debugging", "debugging": "debugging",
	"enterprise": "enterprise",
}

// ExportMethod returns Xcode's name for an export method.
func ExportMethod(m string) (string, error) {
	if m == "" {
		return "app-store-connect", nil
	}
	if x, ok := exportMethods[m]; ok {
		return x, nil
	}
	return "", fmt.Errorf("export method %q: use app-store-connect, ad-hoc, development or enterprise", m)
}

// distribution reports whether an export method signs with a distribution
// certificate (else a development one).
func distribution(method string) bool { return method != "debugging" }

// profileKind is the kind of provisioning profile an export method needs.
func profileKind(method string) string {
	switch method {
	case "release-testing":
		return "ad-hoc"
	case "debugging":
		return "development"
	case "enterprise":
		return "enterprise"
	}
	return "app-store"
}

// Identity is a codesigning identity in the keychain.
type Identity struct {
	// Hash is the certificate's SHA-1, as codesign and find-identity
	// name it; Name its common name, such as "Apple Distribution: Jane
	// Doe (ABCDE12345)".
	Hash, Name string
	// Team is the certificate's team (its organizational unit).
	Team string
	// Expires is when the certificate expires.
	Expires time.Time
}

// Kind is distribution, development, developer-id or other.
func (i Identity) Kind() string {
	switch {
	case strings.HasPrefix(i.Name, "Apple Distribution:"), strings.HasPrefix(i.Name, "iPhone Distribution:"):
		return "distribution"
	case strings.HasPrefix(i.Name, "Apple Development:"), strings.HasPrefix(i.Name, "iPhone Developer:"):
		return "development"
	case strings.HasPrefix(i.Name, "Developer ID"):
		return "developer-id"
	}
	return "other"
}

func (i Identity) String() string {
	s := i.Name
	if i.Team != "" {
		s += " (team " + i.Team + ")"
	}
	return s
}

var identityLine = regexp.MustCompile(`^\s*\d+\)\s+([0-9A-F]{40})\s+"(.+)"`)

// parseIdentities reads security find-identity -v's list.
func parseIdentities(out string) []Identity {
	var ids []Identity
	for _, l := range strings.Split(out, "\n") {
		if m := identityLine.FindStringSubmatch(l); m != nil {
			ids = append(ids, Identity{Hash: m[1], Name: m[2]})
		}
	}
	return ids
}

// Identities lists the valid codesigning identities in the keychain
// (security find-identity -v -p codesigning), with their certificates'
// teams.
func Identities() ([]Identity, error) {
	out, err := exec.Command("/usr/bin/security", "find-identity", "-v", "-p", "codesigning").Output()
	if err != nil {
		return nil, fmt.Errorf("security find-identity: %w", err)
	}
	ids := parseIdentities(string(out))
	for i := range ids {
		pemOut, err := exec.Command("/usr/bin/security", "find-certificate", "-a", "-p", "-c", ids[i].Name).Output()
		if err != nil {
			continue
		}
		for rest := pemOut; ; {
			var blk *pem.Block
			blk, rest = pem.Decode(rest)
			if blk == nil {
				break
			}
			sum := sha1.Sum(blk.Bytes) //nolint:gosec // the identity's name, not a security check
			if !strings.EqualFold(hex.EncodeToString(sum[:]), ids[i].Hash) {
				continue
			}
			if c, err := x509.ParseCertificate(blk.Bytes); err == nil {
				if len(c.Subject.OrganizationalUnit) > 0 {
					ids[i].Team = c.Subject.OrganizationalUnit[0]
				}
				ids[i].Expires = c.NotAfter
			}
		}
	}
	return ids, nil
}

// Profile is a provisioning profile.
type Profile struct {
	UUID, Name, Team string
	// AppID is the application identifier, such as
	// ABCDE12345.com.example.todos or ABCDE12345.*.
	AppID string
	// Kind is development, ad-hoc, app-store or enterprise.
	Kind    string
	Expires time.Time
	// Certs are the SHA-1s of the certificates it allows to sign.
	Certs []string
	// Entitlements are what it allows.
	Entitlements map[string]any
	// Path is its file.
	Path string
}

// ParseProfile reads a decoded provisioning profile (security cms -D).
func ParseProfile(data []byte) (*Profile, error) {
	v, err := decodePlist(data)
	if err != nil {
		return nil, err
	}
	m, ok := v.(map[string]any)
	if !ok {
		return nil, errors.New("a provisioning profile's plist is a dictionary")
	}
	p := &Profile{UUID: plistString(m, "UUID"), Name: plistString(m, "Name")}
	if teams, ok := m["TeamIdentifier"].([]any); ok && len(teams) > 0 {
		p.Team, _ = teams[0].(string)
	}
	p.Entitlements, _ = m["Entitlements"].(map[string]any)
	p.AppID = plistString(p.Entitlements, "application-identifier")
	p.Expires, _ = m["ExpirationDate"].(time.Time)
	for _, c := range asList(m["DeveloperCertificates"]) {
		if der, ok := c.([]byte); ok {
			sum := sha1.Sum(der) //nolint:gosec // matches the identity's name
			p.Certs = append(p.Certs, strings.ToUpper(hex.EncodeToString(sum[:])))
		}
	}
	_, devices := m["ProvisionedDevices"]
	debug, _ := p.Entitlements["get-task-allow"].(bool)
	switch {
	case m["ProvisionsAllDevices"] == true:
		p.Kind = "enterprise"
	case devices && debug:
		p.Kind = "development"
	case devices:
		p.Kind = "ad-hoc"
	default:
		p.Kind = "app-store"
	}
	if p.UUID == "" || p.AppID == "" {
		return nil, errors.New("not a provisioning profile: no UUID or application-identifier")
	}
	return p, nil
}

func asList(v any) []any {
	l, _ := v.([]any)
	return l
}

// Matches reports whether the profile is for the bundle identifier.
func (p *Profile) Matches(bundleID string) bool {
	id := strings.TrimPrefix(p.AppID, p.Team+".")
	if id == bundleID || id == "*" {
		return true
	}
	return strings.HasSuffix(id, ".*") && strings.HasPrefix(bundleID, strings.TrimSuffix(id, "*"))
}

func (p *Profile) String() string {
	return fmt.Sprintf("%s (%s, %s, %s, expires %s)", p.Name, p.UUID, p.Kind, p.AppID, p.Expires.Format("2006-01-02"))
}

// ProfileDirs are where Xcode keeps provisioning profiles: Xcode 16's
// place, and the older one.
func ProfileDirs() []string {
	home, _ := os.UserHomeDir()
	return []string{
		filepath.Join(home, "Library", "Developer", "Xcode", "UserData", "Provisioning Profiles"),
		filepath.Join(home, "Library", "MobileDevice", "Provisioning Profiles"),
	}
}

// ReadProfile decodes a .mobileprovision file (security cms -D).
func ReadProfile(path string) (*Profile, error) {
	out, err := exec.Command("/usr/bin/security", "cms", "-D", "-i", path).Output()
	if err != nil {
		return nil, fmt.Errorf("%s: security cms -D: %w", path, err)
	}
	p, err := ParseProfile(out)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	p.Path = path
	return p, nil
}

// Profiles reads the provisioning profiles on this Mac.
func Profiles() []*Profile {
	var out []*Profile
	seen := map[string]bool{}
	for _, d := range ProfileDirs() {
		es, _ := os.ReadDir(d)
		for _, e := range es {
			if filepath.Ext(e.Name()) != ".mobileprovision" {
				continue
			}
			p, err := ReadProfile(filepath.Join(d, e.Name()))
			if err != nil || seen[p.UUID] {
				continue
			}
			seen[p.UUID] = true
			out = append(out, p)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// iosSigning is how an archive is signed and exported, once checked.
type iosSigning struct {
	// Method is Xcode's export method.
	Method string
	Team   string
	// Manual signing: the identity and profile, and the notification
	// service extension's profile.
	Identity   *Identity
	Profile    *Profile
	ExtProfile *Profile
	// Ext: the app has the notification service extension.
	Ext      bool
	Unsigned bool
	Updates  bool
}

// signingEnv is what checkIOSSigning looks at: the keychain's identities
// and this Mac's profiles (functions, so tests give their own).
type signingEnv struct {
	identities func() ([]Identity, error)
	profiles   func() []*Profile
	readFile   func(string) (*Profile, error)
	now        time.Time
}

func defaultSigningEnv() signingEnv {
	return signingEnv{identities: Identities, profiles: Profiles, readFile: ReadProfile, now: time.Now()}
}

// checkIOSSigning works out how to sign c's store build and checks that
// the keychain and this Mac have what that needs. Its errors list what
// is there.
func checkIOSSigning(c Config, r IOSRelease, team string, env signingEnv) (*iosSigning, error) {
	method, err := ExportMethod(r.Method)
	if err != nil {
		return nil, err
	}
	s := &iosSigning{Method: method, Team: team, Unsigned: r.Unsigned, Updates: r.ProvisioningUpdates, Ext: c.HasServiceExtension()}
	if r.Unsigned {
		return s, nil
	}
	manual := r.Identity != "" || r.Profile != ""
	if manual && (r.Identity == "" || r.Profile == "") {
		return nil, errors.New("manual signing needs both -identity and -profile (or neither, for automatic signing with -team)")
	}
	if manual && s.Ext && r.ExtensionProfile == "" {
		return nil, fmt.Errorf("the app has a notification service extension (mobile.push), whose bundle identifier %s needs its own profile: pass -extension-profile, or set mobile.push.serviceExtension to false",
			c.ServiceExtensionID())
	}
	if r.ExtensionProfile != "" && !s.Ext {
		return nil, errors.New("-extension-profile is for an app with the notification service extension (mobile.push)")
	}
	ids, err := env.identities()
	if err != nil {
		return nil, err
	}
	have := func() string {
		if len(ids) == 0 {
			return "The keychain has no codesigning identities."
		}
		var l []string
		for _, i := range ids {
			l = append(l, "  "+i.String())
		}
		return "The keychain has:\n" + strings.Join(l, "\n")
	}
	want := "development"
	if distribution(method) {
		want = "distribution"
	}
	howCert := "Create one in Xcode (Settings › Accounts › Manage Certificates) or at developer.apple.com, and install it with its private key."
	if !manual {
		if team == "" {
			return nil, errors.New("a store build needs a team: -team TEAMID or mobile.ios.team in tern.json (or -identity and -profile for manual signing)")
		}
		s.Team = team
		// Archiving signs with a development certificate, exporting with
		// the method's.
		for _, kind := range sortedStrings([]string{"development", want}) {
			found := false
			for _, i := range ids {
				if i.Kind() == kind && (i.Team == "" || i.Team == team) {
					found = true
				}
			}
			if !found && !r.ProvisioningUpdates {
				return nil, fmt.Errorf("no %s certificate of team %s in the keychain, which automatic signing for %s needs. %s\n%s", kind, team, r.methodName(), howCert, have())
			}
		}
		if !r.ProvisioningUpdates {
			if err := checkAutoProfiles(c, team, method, env); err != nil {
				return nil, err
			}
		}
		return s, nil
	}
	for i := range ids {
		if ids[i].Name == r.Identity || strings.EqualFold(ids[i].Hash, r.Identity) {
			s.Identity = &ids[i]
			break
		}
	}
	if s.Identity == nil {
		return nil, fmt.Errorf("no codesigning identity %q in the keychain. %s\n%s", r.Identity, howCert, have())
	}
	if k := s.Identity.Kind(); k != want {
		return nil, fmt.Errorf("%s is a %s identity; %s needs a %s one (Apple %s: …).\n%s", s.Identity.Name, k, r.methodName(), want, capitalize(want), have())
	}
	if !s.Identity.Expires.IsZero() && s.Identity.Expires.Before(env.now) {
		return nil, fmt.Errorf("%s expired on %s", s.Identity.Name, s.Identity.Expires.Format("2006-01-02"))
	}
	prof, err := findProfile(r.Profile, env)
	if err != nil {
		return nil, err
	}
	if err := checkProfile(prof, c, method, s.Identity, env.now); err != nil {
		return nil, err
	}
	s.Profile = prof
	if s.Team == "" {
		s.Team = prof.Team
	}
	if prof.Team != s.Team {
		return nil, fmt.Errorf("profile %s is team %s's, not %s's", prof.Name, prof.Team, s.Team)
	}
	if s.Ext {
		ext, err := findProfile(r.ExtensionProfile, env)
		if err != nil {
			return nil, err
		}
		if err := checkExtProfile(ext, c, method, s.Identity, env.now); err != nil {
			return nil, err
		}
		if ext.Team != s.Team {
			return nil, fmt.Errorf("profile %s is team %s's, not %s's", ext.Name, ext.Team, s.Team)
		}
		s.ExtProfile = ext
	}
	return s, nil
}

// checkExtProfile checks that a profile can sign the notification service
// extension: its bundle identifier, the method's kind, the certificate.
// The extension needs no entitlements.
func checkExtProfile(p *Profile, c Config, method string, id *Identity, now time.Time) error {
	ext := c
	ext.BundleID = c.ServiceExtensionID()
	ext.Push, ext.Links = Push{}, nil
	if err := checkProfile(p, ext, method, id, now); err != nil {
		return fmt.Errorf("the notification service extension: %w", err)
	}
	return nil
}

func (r IOSRelease) methodName() string {
	if r.Method == "" {
		return "app-store-connect"
	}
	return r.Method
}

func capitalize(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// findProfile finds a profile by file, UUID or name.
func findProfile(ref string, env signingEnv) (*Profile, error) {
	if strings.HasSuffix(ref, ".mobileprovision") || strings.ContainsRune(ref, os.PathSeparator) {
		return env.readFile(ref)
	}
	all := env.profiles()
	for _, p := range all {
		if strings.EqualFold(p.UUID, ref) || p.Name == ref {
			return p, nil
		}
	}
	return nil, fmt.Errorf("no provisioning profile %q on this Mac (in %s). Download it at developer.apple.com and pass its file, or install it.\n%s",
		ref, strings.Join(ProfileDirs(), " or "), listProfiles(all))
}

func listProfiles(all []*Profile) string {
	if len(all) == 0 {
		return "This Mac has no provisioning profiles."
	}
	var l []string
	for _, p := range all {
		l = append(l, "  "+p.String())
	}
	return "This Mac has:\n" + strings.Join(l, "\n")
}

// checkProfile checks that a profile can sign c for the method with id.
func checkProfile(p *Profile, c Config, method string, id *Identity, now time.Time) error {
	if !p.Matches(c.BundleID) {
		return fmt.Errorf("profile %s is for %s, not %s", p.Name, p.AppID, c.BundleID)
	}
	if want := profileKind(method); p.Kind != want {
		return fmt.Errorf("profile %s is a %s profile; export method %s needs an %s one", p.Name, p.Kind, method, want)
	}
	if !p.Expires.IsZero() && p.Expires.Before(now) {
		return fmt.Errorf("profile %s expired on %s", p.Name, p.Expires.Format("2006-01-02"))
	}
	if id != nil {
		ok := false
		for _, h := range p.Certs {
			if strings.EqualFold(h, id.Hash) {
				ok = true
			}
		}
		if !ok {
			return fmt.Errorf("profile %s doesn't include the certificate of %s; make the profile with it, or sign with one it includes", p.Name, id.Name)
		}
	}
	if c.Push.Enabled {
		env, _ := p.Entitlements["aps-environment"].(string)
		if env == "" {
			return fmt.Errorf("profile %s has no push entitlement (aps-environment), which mobile.push needs: turn on Push Notifications for the App ID and make the profile again", p.Name)
		}
	}
	if len(c.Links) > 0 {
		if _, ok := p.Entitlements[associatedDomains]; !ok {
			return fmt.Errorf("profile %s has no Associated Domains entitlement, which mobile.links needs: turn on Associated Domains for the App ID and make the profile again", p.Name)
		}
	}
	return nil
}

// checkAutoProfiles checks, for automatic signing without provisioning
// updates, that this Mac has a profile Xcode can pick for archiving, for
// the app and its notification service extension.
func checkAutoProfiles(c Config, team, method string, env signingEnv) error {
	if err := checkAutoProfilesFor(c, team, method, env); err != nil {
		return err
	}
	if !c.HasServiceExtension() {
		return nil
	}
	ext := c
	ext.BundleID = c.ServiceExtensionID()
	ext.Push, ext.Links = Push{}, nil
	if err := checkAutoProfilesFor(ext, team, method, env); err != nil {
		return fmt.Errorf("the notification service extension (mobile.push; serviceExtension false leaves it out): %w", err)
	}
	return nil
}

func checkAutoProfilesFor(c Config, team, method string, env signingEnv) error {
	all := env.profiles()
	var dev, dist bool
	for _, p := range all {
		if p.Team != team || !p.Matches(c.BundleID) || (!p.Expires.IsZero() && p.Expires.Before(env.now)) {
			continue
		}
		if c.Push.Enabled {
			if _, ok := p.Entitlements["aps-environment"]; !ok {
				continue
			}
		}
		if len(c.Links) > 0 {
			if _, ok := p.Entitlements[associatedDomains]; !ok {
				continue
			}
		}
		switch p.Kind {
		case "development":
			dev = true
		case profileKind(method):
			dist = true
		}
	}
	need := ""
	switch {
	case !dev:
		need = "a development profile"
	case !dist && method != "debugging":
		need = "an " + profileKind(method) + " profile"
	}
	if need == "" {
		return nil
	}
	push := ""
	if c.Push.Enabled {
		push = " with the push entitlement (mobile.push)"
	}
	return fmt.Errorf("automatic signing needs %s for %s of team %s%s on this Mac, and Tern doesn't ask Apple for one. "+
		"Open the project in Xcode once with your account (Signing & Capabilities), download the profile at developer.apple.com, "+
		"or pass -allow-provisioning-updates to let xcodebuild create it with the account in Xcode.\n%s",
		need, c.BundleID, team, push, listProfiles(all))
}

// ExportOptions is the ExportOptions.plist for s and the app.
func (s *iosSigning) ExportOptions(c Config) ([]byte, error) {
	o := orderedPlist("method", s.Method, "destination", "export")
	if s.Team != "" {
		o.set("teamID", s.Team)
	}
	if s.Profile != nil {
		o.set("signingStyle", "manual")
		o.set("signingCertificate", s.Identity.Name)
		profiles := map[string]any{c.BundleID: s.Profile.UUID}
		if s.ExtProfile != nil {
			profiles[c.ServiceExtensionID()] = s.ExtProfile.UUID
		}
		o.set("provisioningProfiles", profiles)
	} else {
		o.set("signingStyle", "automatic")
	}
	// dSYMs go up with the build, for App Store Connect's crash reports;
	// no bitcode (Xcode 14 dropped it); the build number is tern.json's.
	o.set("uploadSymbols", true)
	o.set("compileBitcode", false)
	o.set("stripSwiftSymbols", true)
	o.set("manageAppVersionAndBuildNumber", false)
	if s.Method != "app-store-connect" {
		o.set("thinning", "<none>")
	}
	return encodePlist(o)
}

// archiveArgs are xcodebuild's arguments for archiving.
func (s *iosSigning) archiveArgs(name, archive, derived string) []string {
	args := []string{"archive", "-project", name + ".xcodeproj", "-scheme", name, "-configuration", "Release",
		"-destination", "generic/platform=iOS", "-archivePath", archive, "-derivedDataPath", derived,
		"ENABLE_BITCODE=NO", "DEBUG_INFORMATION_FORMAT=dwarf-with-dsym", "COPY_PHASE_STRIP=YES"}
	switch {
	case s.Unsigned:
		args = append(args, "CODE_SIGNING_ALLOWED=NO", "CODE_SIGNING_REQUIRED=NO", "CODE_SIGN_IDENTITY=")
		if s.Team != "" {
			args = append(args, "DEVELOPMENT_TEAM="+s.Team)
		}
	case s.Profile != nil && s.Ext:
		// Each target names its profile in project.yml from these.
		args = append(args, "CODE_SIGN_STYLE=Manual", "CODE_SIGN_IDENTITY="+s.Identity.Name,
			"TERN_APP_PROFILE="+s.Profile.UUID, "TERN_EXTENSION_PROFILE="+s.ExtProfile.UUID, "DEVELOPMENT_TEAM="+s.Team)
	case s.Profile != nil:
		args = append(args, "CODE_SIGN_STYLE=Manual", "CODE_SIGN_IDENTITY="+s.Identity.Name,
			"PROVISIONING_PROFILE_SPECIFIER="+s.Profile.UUID, "DEVELOPMENT_TEAM="+s.Team)
	default:
		args = append(args, "CODE_SIGN_STYLE=Automatic", "DEVELOPMENT_TEAM="+s.Team)
	}
	if s.Updates {
		args = append(args, "-allowProvisioningUpdates")
	}
	return args
}

// installProfile copies a profile given as a file to where xcodebuild
// finds it by UUID, unless it is there.
func installProfiles(ps ...*Profile) error {
	for _, p := range ps {
		if err := installProfile(p); err != nil {
			return err
		}
	}
	return nil
}

func installProfile(p *Profile) error {
	if p == nil || p.Path == "" {
		return nil
	}
	dst := filepath.Join(ProfileDirs()[0], p.UUID+".mobileprovision")
	if isFile(dst) {
		return nil
	}
	b, err := os.ReadFile(p.Path)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	return os.WriteFile(dst, b, 0o644)
}

// Archive generates the Xcode project and archives the app into
// out/<name>.xcarchive; it returns the archive's path.
func (t *Tools) Archive(p *Project, s *iosSigning, out string) (string, error) {
	if _, err := exec.LookPath("xcodegen"); err != nil {
		return "", errors.New("XcodeGen is not installed (https://github.com/yonaskolb/XcodeGen; brew install xcodegen)")
	}
	if err := installProfiles(s.Profile, s.ExtProfile); err != nil {
		return "", err
	}
	if err := t.run(p.Dir, "xcodegen", "generate", "--quiet"); err != nil {
		return "", err
	}
	name := p.Config.ProjectName()
	archive := filepath.Join(out, name+".xcarchive")
	_ = os.RemoveAll(archive)
	if err := os.MkdirAll(out, 0o755); err != nil {
		return "", err
	}
	if err := t.run(p.Dir, "xcodebuild", s.archiveArgs(name, archive, filepath.Join(p.Dir, "derived"))...); err != nil {
		return "", err
	}
	return archive, nil
}

// Export writes ExportOptions.plist and exports the archive's .ipa into
// out; it returns the .ipa's path.
func (t *Tools) Export(p *Project, s *iosSigning, archive, out string) (string, error) {
	opts, err := s.ExportOptions(p.Config)
	if err != nil {
		return "", err
	}
	plistPath := filepath.Join(p.Dir, "ExportOptions.plist")
	if err := os.WriteFile(plistPath, opts, 0o644); err != nil {
		return "", err
	}
	tmp := filepath.Join(p.Dir, "export")
	_ = os.RemoveAll(tmp)
	args := []string{"-exportArchive", "-archivePath", archive, "-exportPath", tmp, "-exportOptionsPlist", plistPath}
	if s.Updates {
		args = append(args, "-allowProvisioningUpdates")
	}
	if err := t.run(p.Dir, "xcodebuild", args...); err != nil {
		return "", err
	}
	es, err := os.ReadDir(tmp)
	if err != nil {
		return "", err
	}
	for _, e := range es {
		if filepath.Ext(e.Name()) == ".ipa" {
			ipa := filepath.Join(out, p.Config.ProjectName()+".ipa")
			_ = os.Remove(ipa)
			if err := os.Rename(filepath.Join(tmp, e.Name()), ipa); err != nil {
				return "", err
			}
			return ipa, nil
		}
	}
	return "", fmt.Errorf("xcodebuild -exportArchive wrote no .ipa into %s", tmp)
}

// devMarkers are what a release binary must not contain: the dev host's
// Go side, which runs the bundle in QuickJS and talks to tern native dev.
var devMarkers = []string{"modernc.org/quickjs", "github.com/Unfield/Tern/mobile/dev."}

// CheckNoDevCode fails if the binary at path has the dev host's code in
// it.
func CheckNoDevCode(path string) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	for _, m := range devMarkers {
		if bytes.Contains(b, []byte(m)) {
			return fmt.Errorf("%s contains %s: the dev host's code is in a release build", path, m)
		}
	}
	return nil
}

// archiveInfo reads an archive's Info.plist: the app's bundle identifier,
// version and build.
func archiveInfo(archive string) (id, version, build string, err error) {
	b, err := os.ReadFile(filepath.Join(archive, "Info.plist"))
	if err != nil {
		return "", "", "", err
	}
	v, err := decodePlist(b)
	if err != nil {
		return "", "", "", err
	}
	m, _ := v.(map[string]any)
	app, _ := m["ApplicationProperties"].(map[string]any)
	return plistString(app, "CFBundleIdentifier"), plistString(app, "CFBundleShortVersionString"), plistString(app, "CFBundleVersion"), nil
}

// associatedDomains is the entitlement universal links need.
const associatedDomains = "com.apple.developer.associated-domains"
