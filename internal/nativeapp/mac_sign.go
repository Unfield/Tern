package nativeapp

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Signed Mac builds (tern native build -mac -sign ...). A plain -mac build
// is signed to run on this Mac only ("-"). With -sign:
//
//   - development signs with the team's Apple Development certificate,
//     for the team's own Macs. Without -allow-provisioning-updates it
//     needs no provisioning profile and carries no entitlement that needs
//     one; with it, Xcode signs automatically and the app gets push
//     (mobile.push) and associated domains (mobile.links), for which
//     Xcode creates a profile with the account in Xcode.
//   - developer-id signs with the Developer ID Application certificate,
//     with the hardened runtime, for Macs outside the App Store: notarized
//     (-notary-profile) Gatekeeper opens it.
//
// Both are sandboxed (App Sandbox): network client, the camera and the
// location when the app uses them, and the files the user picks
// (mobile.mac.files). Tern finds the certificate in the keychain and
// reads the team from it; neither is written anywhere but the project.

// MacSign configures a signed Mac build.
type MacSign struct {
	// Mode is development or developer-id.
	Mode string
	// Identity is the codesigning identity's name or SHA-1 (default: the
	// keychain's only one of the kind); Team the team (default: the
	// certificate's).
	Identity, Team string
	// ProvisioningUpdates (development) signs automatically, letting
	// xcodebuild create profiles with the account in Xcode.
	ProvisioningUpdates bool
	// NotaryProfile (developer-id) is the name of a notarytool keychain
	// profile (xcrun notarytool store-credentials): the app is
	// submitted for notarization, waited for, and stapled.
	NotaryProfile string

	// hash is the identity's SHA-1, found at build time.
	hash string
}

// MacSignModes are the -sign values.
var MacSignModes = []string{"development", "developer-id"}

// check reports a MacSign that can't be built.
func (s *MacSign) check() error {
	switch s.Mode {
	case "development", "developer-id":
	default:
		return fmt.Errorf("-sign %q: use development or developer-id", s.Mode)
	}
	if s.NotaryProfile != "" && s.Mode != "developer-id" {
		return errors.New("-notary-profile notarizes a Developer ID build: add -sign developer-id")
	}
	if s.ProvisioningUpdates && s.Mode != "development" {
		return errors.New("-allow-provisioning-updates goes with -sign development: a Developer ID build has no profile")
	}
	return nil
}

// identityKind is the certificate kind a mode signs with.
func (s *MacSign) identityKind() string {
	if s.Mode == "developer-id" {
		return "developer-id"
	}
	return "development"
}

// resolve finds the identity in ids and the team.
func (s *MacSign) resolve(ids []Identity) error {
	kind := s.identityKind()
	var fits []Identity
	for _, id := range ids {
		if id.Kind() != kind {
			continue
		}
		if s.Mode == "developer-id" && !strings.HasPrefix(id.Name, "Developer ID Application:") {
			continue
		}
		if s.Identity != "" && !strings.EqualFold(id.Hash, s.Identity) && id.Name != s.Identity {
			continue
		}
		if s.Team != "" && id.Team != "" && id.Team != s.Team {
			continue
		}
		fits = append(fits, id)
	}
	what := map[string]string{"development": "an Apple Development", "developer-id": "a Developer ID Application"}[kind]
	switch len(fits) {
	case 0:
		if s.Identity != "" {
			return fmt.Errorf("-sign %s: no %s certificate named %q in the keychain (security find-identity -v -p codesigning lists them)", s.Mode, what, s.Identity)
		}
		return fmt.Errorf("-sign %s needs %s certificate in the keychain: create one in Xcode (Settings → Accounts → Manage Certificates)", s.Mode, what)
	case 1:
	default:
		return fmt.Errorf("-sign %s: the keychain has %d %s certificates: name one with -identity or -team", s.Mode, len(fits), what)
	}
	s.hash = fits[0].Hash
	if s.Team == "" {
		s.Team = fits[0].Team
	}
	if s.Team == "" {
		return fmt.Errorf("-sign %s: the certificate names no team: give -team", s.Mode)
	}
	return nil
}

// xcodeSettings are xcodebuild's signing settings for a signed Mac build.
func (s *MacSign) xcodeSettings() []string {
	if s.Mode == "development" && s.ProvisioningUpdates {
		return []string{"-allowProvisioningUpdates", "CODE_SIGNING_ALLOWED=YES", "CODE_SIGN_STYLE=Automatic",
			"CODE_SIGN_IDENTITY=Apple Development", "DEVELOPMENT_TEAM=" + s.Team}
	}
	args := []string{"CODE_SIGNING_ALLOWED=YES", "CODE_SIGN_STYLE=Manual", "CODE_SIGN_IDENTITY=" + s.hash,
		"DEVELOPMENT_TEAM=" + s.Team, "PROVISIONING_PROFILE_SPECIFIER="}
	if s.Mode == "developer-id" {
		// The hardened runtime, which notarization requires, and a secure
		// timestamp only when notarizing: codesign asks Apple's
		// timestamp server for it.
		flags := "--timestamp=none"
		if s.NotaryProfile != "" {
			flags = "--timestamp"
		}
		// No get-task-allow (a debugger's), which notarization refuses.
		args = append(args, "ENABLE_HARDENED_RUNTIME=YES", "OTHER_CODE_SIGN_FLAGS="+flags, "CODE_SIGN_INJECT_BASE_ENTITLEMENTS=NO")
	}
	return args
}

// profiled reports whether the build has a provisioning profile, which
// push and associated domains need.
func (s *MacSign) profiled() bool {
	return s != nil && s.Mode == "development" && s.ProvisioningUpdates
}

// entitlement is one of a signed Mac app's entitlements.
type entitlement struct {
	key string
	val any // bool, string or []string
}

// macEntitlements are a signed Mac build's App Sandbox entitlements.
func (p *Project) macEntitlements(grants []grant) []entitlement {
	es := []entitlement{{"com.apple.security.app-sandbox", true}, {"com.apple.security.network.client", true}}
	switch p.Config.Mac.Files {
	case "", "readwrite":
		es = append(es, entitlement{"com.apple.security.files.user-selected.read-write", true})
	case "read":
		es = append(es, entitlement{"com.apple.security.files.user-selected.read-only", true})
	}
	for _, g := range grants {
		switch g.Name {
		case "camera":
			es = append(es, entitlement{"com.apple.security.device.camera", true})
		case "location":
			es = append(es, entitlement{"com.apple.security.personal-information.location", true})
		case "microphone":
			es = append(es, entitlement{"com.apple.security.device.audio-input", true})
		case "contacts":
			es = append(es, entitlement{"com.apple.security.personal-information.addressbook", true})
		case "calendar":
			es = append(es, entitlement{"com.apple.security.personal-information.calendars", true})
		case "photos":
			es = append(es, entitlement{"com.apple.security.personal-information.photos-library", true})
		}
	}
	if p.MacSign.profiled() {
		if c := p.Config; c.Push.Enabled {
			es = append(es, entitlement{"com.apple.developer.aps-environment", c.Push.Environment})
		}
		if len(p.Config.Links) > 0 {
			var ds []string
			for _, d := range p.Config.Links {
				ds = append(ds, "applinks:"+d)
			}
			for _, d := range p.Config.Links {
				ds = append(ds, "webcredentials:"+d)
			}
			es = append(es, entitlement{"com.apple.developer.associated-domains", ds})
		}
	}
	return es
}

// notarize submits a Developer ID build for notarization with notarytool's
// keychain profile, waits for Apple's answer, and staples the ticket to
// the app; zip is the app zipped for the upload (ditto).
func (t *Tools) notarize(app, zip, profile string) error {
	if err := t.run(filepath.Dir(app), "/usr/bin/ditto", "-c", "-k", "--keepParent", app, zip); err != nil {
		return err
	}
	if err := t.run(filepath.Dir(app), "xcrun", notarizeArgs(zip, profile)...); err != nil {
		return fmt.Errorf("notarization: %w (xcrun notarytool log <id> --keychain-profile %s says why)", err, profile)
	}
	if err := t.run(filepath.Dir(app), "xcrun", "stapler", "staple", app); err != nil {
		return err
	}
	// The zip again, with the ticket stapled: what to hand out.
	_ = os.Remove(zip)
	return t.run(filepath.Dir(app), "/usr/bin/ditto", "-c", "-k", "--keepParent", app, zip)
}

// notarizeArgs are xcrun's arguments to notarize zip.
func notarizeArgs(zip, profile string) []string {
	return []string{"notarytool", "submit", zip, "--keychain-profile", profile, "--wait"}
}

// verifyMacSignature checks the built app's signature (codesign --verify)
// and, for Developer ID, that it has the hardened runtime.
func verifyMacSignature(app string, s *MacSign, log io.Writer) error {
	out, err := exec.Command("/usr/bin/codesign", "--verify", "--deep", "--strict", app).CombinedOutput()
	if err != nil {
		return fmt.Errorf("codesign --verify: %s", strings.TrimSpace(string(out)))
	}
	if s.Mode != "developer-id" {
		return nil
	}
	out, err = exec.Command("/usr/bin/codesign", "-d", "--verbose=2", app).CombinedOutput()
	if err != nil {
		return fmt.Errorf("codesign -d: %s", strings.TrimSpace(string(out)))
	}
	if !strings.Contains(string(out), "runtime") {
		return errors.New("the app isn't signed with the hardened runtime, which notarization requires")
	}
	return nil
}
