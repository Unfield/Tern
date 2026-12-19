package nativeapp

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

// Android App Bundles without bundletool: an .aab is a zip with one
// directory per module (here only base/) whose resources are in aapt2's
// protobuf format, plus BundleConfig.pb. aapt2 link --proto-format makes
// the manifest, resources.pb and res/ in that format; Build moves them
// into the bundle's layout and adds the dex, the native library and the
// two small protobuf files, which are encoded here by hand:
//
//	base/manifest/AndroidManifest.xml   (proto XML)
//	base/dex/classes.dex
//	base/res/…                          (proto XML, PNGs)
//	base/resources.pb
//	base/lib/arm64-v8a/libgojni.so
//	base/native.pb                      (which ABI each lib/ directory is)
//	BundleConfig.pb                     (the bundletool version)
//
// Google Play turns the bundle into APKs with bundletool on its side.

// bundletoolVersion is the version BundleConfig.pb names: the format the
// bundle follows. Play reads it to decide how to build APKs.
const bundletoolVersion = "1.18.1"

// abiAliases are bundletool's AbiAlias values (targeting.proto).
var abiAliases = map[string]uint64{"armeabi": 1, "armeabi-v7a": 2, "arm64-v8a": 3, "x86": 4, "x86_64": 5, "riscv64": 8}

// Protocol buffers' wire format, for the bundle's small files.

func pbVarint(b []byte, v uint64) []byte {
	for v >= 0x80 {
		b = append(b, byte(v)|0x80)
		v >>= 7
	}
	return append(b, byte(v))
}

func pbBytes(b []byte, field int, v []byte) []byte {
	b = pbVarint(b, uint64(field)<<3|2)
	b = pbVarint(b, uint64(len(v)))
	return append(b, v...)
}

func pbUint(b []byte, field int, v uint64) []byte {
	b = pbVarint(b, uint64(field)<<3)
	return pbVarint(b, v)
}

// bundleConfig is BundleConfig.pb: BundleConfig{bundletool: Bundletool{version}}.
func bundleConfig() []byte {
	return pbBytes(nil, 1, pbBytes(nil, 2, []byte(bundletoolVersion)))
}

// nativeConfig is native.pb: NativeLibraries{directory: [TargetedNativeDirectory{path:
// "lib/<abi>", targeting: NativeDirectoryTargeting{abi: Abi{alias}}}]}.
func nativeConfig(abis []string) ([]byte, error) {
	var out []byte
	for _, abi := range abis {
		alias, ok := abiAliases[abi]
		if !ok {
			return nil, fmt.Errorf("no bundletool ABI for %q", abi)
		}
		targeting := pbBytes(nil, 1, pbUint(nil, 1, alias))
		dir := pbBytes(pbBytes(nil, 1, []byte("lib/"+abi)), 2, targeting)
		out = pbBytes(out, 1, dir)
	}
	return out, nil
}

// writeAAB writes the bundle at dst from aapt2's proto-format link
// output (protoAPK), the dex, the native libraries (ABI to path) and the
// prebuilt libraries' native libraries (name in the APK to path).
func writeAAB(dst, protoAPK string, dexes []string, libs, native map[string]string) error {
	r, err := zip.OpenReader(protoAPK)
	if err != nil {
		return err
	}
	defer func() { _ = r.Close() }()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	w := zip.NewWriter(out)
	fail := func(err error) error {
		_ = w.Close()
		_ = out.Close()
		_ = os.Remove(dst)
		return err
	}
	add := func(name string, src io.Reader) error {
		fw, err := w.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Deflate})
		if err != nil {
			return err
		}
		_, err = io.Copy(fw, src)
		return err
	}
	addFile := func(name, file string) error {
		f, err := os.Open(file)
		if err != nil {
			return err
		}
		defer func() { _ = f.Close() }()
		return add(name, f)
	}
	if err := add("BundleConfig.pb", strings.NewReader(string(bundleConfig()))); err != nil {
		return fail(err)
	}
	manifest := false
	for _, f := range r.File {
		var name string
		switch {
		case f.Name == "AndroidManifest.xml":
			name, manifest = "base/manifest/AndroidManifest.xml", true
		case f.Name == "resources.pb", strings.HasPrefix(f.Name, "res/"), strings.HasPrefix(f.Name, "assets/"):
			name = "base/" + f.Name
		case strings.HasSuffix(f.Name, "/"):
			continue
		default:
			// Anything else aapt2 put at the APK's root.
			name = "base/root/" + f.Name
		}
		rc, err := f.Open()
		if err != nil {
			return fail(err)
		}
		err = add(name, rc)
		_ = rc.Close()
		if err != nil {
			return fail(err)
		}
	}
	if !manifest {
		return fail(fmt.Errorf("%s has no AndroidManifest.xml: not aapt2's link output", protoAPK))
	}
	for i, dex := range dexes {
		if err := addFile("base/dex/"+dexName(i), dex); err != nil {
			return fail(err)
		}
	}
	abis := make([]string, 0, len(libs))
	for abi := range libs {
		abis = append(abis, abi)
	}
	sort.Strings(abis)
	for _, abi := range abis {
		if err := addFile(path.Join("base/lib", abi, filepath.Base(libs[abi])), libs[abi]); err != nil {
			return fail(err)
		}
	}
	// The prebuilt libraries' native libraries (lib/<abi>/x.so).
	for _, name := range sortedKeys(native) {
		if err := addFile("base/"+name, native[name]); err != nil {
			return fail(err)
		}
	}
	nat, err := nativeConfig(abis)
	if err != nil {
		return fail(err)
	}
	if err := add("base/native.pb", strings.NewReader(string(nat))); err != nil {
		return fail(err)
	}
	if err := w.Close(); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}

// A minimal protobuf reader, for the bundle's manifest (aapt2's
// Resources.proto: XmlNode, XmlElement, XmlAttribute).

type pbField struct {
	num  int
	wire int
	v    uint64
	b    []byte
}

func pbFields(b []byte) ([]pbField, error) {
	var out []pbField
	for len(b) > 0 {
		key, n := readVarint(b)
		if n == 0 {
			return nil, errors.New("protobuf: bad key")
		}
		b = b[n:]
		f := pbField{num: int(key >> 3), wire: int(key & 7)}
		switch f.wire {
		case 0:
			v, n := readVarint(b)
			if n == 0 {
				return nil, errors.New("protobuf: bad varint")
			}
			f.v, b = v, b[n:]
		case 1:
			if len(b) < 8 {
				return nil, errors.New("protobuf: short fixed64")
			}
			b = b[8:]
		case 2:
			l, n := readVarint(b)
			if n == 0 || uint64(len(b)-n) < l {
				return nil, errors.New("protobuf: bad length")
			}
			f.b, b = b[n:n+int(l)], b[n+int(l):]
		case 5:
			if len(b) < 4 {
				return nil, errors.New("protobuf: short fixed32")
			}
			b = b[4:]
		default:
			return nil, fmt.Errorf("protobuf: wire type %d", f.wire)
		}
		out = append(out, f)
	}
	return out, nil
}

func readVarint(b []byte) (uint64, int) {
	var v uint64
	for i := 0; i < len(b) && i < 10; i++ {
		v |= uint64(b[i]&0x7f) << (7 * i)
		if b[i] < 0x80 {
			return v, i + 1
		}
	}
	return 0, 0
}

// BundleManifest is what a bundle's manifest says about the app.
type BundleManifest struct {
	Package, VersionName string
	VersionCode          int
	Debuggable           bool
}

// readProtoManifest reads the <manifest> element's attributes from a
// proto-format AndroidManifest.xml (XmlNode{element: XmlElement{name: 3,
// attribute: 4 XmlAttribute{name: 2, value: 3}, child: 5}}).
func readProtoManifest(b []byte) (*BundleManifest, error) {
	node, err := pbFields(b)
	if err != nil {
		return nil, err
	}
	var elem []byte
	for _, f := range node {
		if f.num == 1 && f.wire == 2 {
			elem = f.b
		}
	}
	m := &BundleManifest{}
	var walk func(elem []byte) error
	walk = func(elem []byte) error {
		fs, err := pbFields(elem)
		if err != nil {
			return err
		}
		name := ""
		for _, f := range fs {
			if f.num == 3 && f.wire == 2 {
				name = string(f.b)
			}
		}
		for _, f := range fs {
			switch {
			case f.num == 4 && f.wire == 2:
				attr, err := pbFields(f.b)
				if err != nil {
					return err
				}
				var an, av string
				for _, a := range attr {
					switch {
					case a.num == 2 && a.wire == 2:
						an = string(a.b)
					case a.num == 3 && a.wire == 2:
						av = string(a.b)
					}
				}
				switch {
				case name == "manifest" && an == "package":
					m.Package = av
				case name == "manifest" && an == "versionName":
					m.VersionName = av
				case name == "manifest" && an == "versionCode":
					_, _ = fmt.Sscan(av, &m.VersionCode)
				case name == "application" && an == "debuggable":
					m.Debuggable = av == "true"
				}
			case f.num == 5 && f.wire == 2 && name == "manifest":
				child, err := pbFields(f.b)
				if err != nil {
					return err
				}
				for _, c := range child {
					if c.num == 1 && c.wire == 2 {
						if err := walk(c.b); err != nil {
							return err
						}
					}
				}
			}
		}
		return nil
	}
	if elem == nil {
		return nil, errors.New("the manifest has no element")
	}
	if err := walk(elem); err != nil {
		return nil, err
	}
	if m.Package == "" {
		return nil, errors.New("the manifest has no package")
	}
	return m, nil
}

// BundleInfo is what an .aab holds, for tern native submit and doctor.
type BundleInfo struct {
	BundleManifest
	// Signed reports a JAR signature (META-INF/*.SF and a signature
	// block); ABIs are the native libraries' ABIs.
	Signed bool
	ABIs   []string
}

// ReadBundle checks an .aab's layout and reads its manifest.
func ReadBundle(file string) (*BundleInfo, error) {
	r, err := zip.OpenReader(file)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	defer func() { _ = r.Close() }()
	info := &BundleInfo{}
	var manifest []byte
	var sf, block, config, dex bool
	for _, f := range r.File {
		switch {
		case f.Name == "BundleConfig.pb":
			config = true
		case f.Name == "base/manifest/AndroidManifest.xml":
			rc, err := f.Open()
			if err != nil {
				return nil, err
			}
			manifest, err = io.ReadAll(rc)
			_ = rc.Close()
			if err != nil {
				return nil, err
			}
		case f.Name == "base/dex/classes.dex":
			dex = true
		case strings.HasPrefix(f.Name, "META-INF/") && strings.HasSuffix(f.Name, ".SF"):
			sf = true
		case strings.HasPrefix(f.Name, "META-INF/") && (strings.HasSuffix(f.Name, ".RSA") || strings.HasSuffix(f.Name, ".EC") || strings.HasSuffix(f.Name, ".DSA")):
			block = true
		case strings.HasPrefix(f.Name, "base/lib/") && strings.HasSuffix(f.Name, ".so"):
			parts := strings.Split(f.Name, "/")
			if len(parts) == 4 {
				info.ABIs = append(info.ABIs, parts[2])
			}
		}
	}
	switch {
	case !config:
		return nil, fmt.Errorf("%s has no BundleConfig.pb: not an Android App Bundle", file)
	case manifest == nil:
		return nil, fmt.Errorf("%s has no base/manifest/AndroidManifest.xml", file)
	case !dex:
		return nil, fmt.Errorf("%s has no base/dex/classes.dex", file)
	}
	m, err := readProtoManifest(manifest)
	if err != nil {
		return nil, fmt.Errorf("%s: the manifest: %w", file, err)
	}
	info.BundleManifest = *m
	info.Signed = sf && block
	info.ABIs = sortedStrings(info.ABIs)
	return info, nil
}
