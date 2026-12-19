package nativeapp

import (
	"archive/zip"
	"bytes"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// Prebuilt Android libraries (binaries.go): .jars and .aars the app's
// modules or tern.json name. A jar's classes are compiled against and
// dexed with the app's; an AAR is unpacked into the project as the
// Firebase libraries are (firebase.go): its classes and jars, its native
// libraries for the build's ABIs (jni/<abi>/*.so, into the APK's
// lib/<abi>/), its assets, its resources (linked with the app's, with the
// R class its code reads) and its manifest's permissions, components and
// meta-data. Unlike the Firebase libraries they aren't shrunk with R8:
// d8 dexes every class, so a library's own ProGuard rules don't matter.

// androidLibFile is a library file and who named it.
type androidLibFile struct {
	owner, path string
}

// libraryBuild is what the build takes from the prebuilt libraries.
type libraryBuild struct {
	// Sources are the libraries' files, as named.
	Sources []string
	// Jars are their classes, to compile against and to dex.
	Jars []string
	// Res are the AARs' res directories; RPackages the packages whose R
	// class their code reads.
	Res, RPackages []string
	// Native are the native libraries by their name in the APK
	// (lib/<abi>/<name>.so).
	Native map[string]string
	// Assets is a folder with every AAR's assets ("" for none).
	Assets string
	// Manifest is what their manifests add to the app's.
	Manifest libManifest
}

// unpackLibraries unpacks the libraries into dir for a build with abis:
// a jar is used where it is; an AAR's classes, jars, resources, assets
// and native libraries are written into dir. An AAR that has native
// libraries but none for one of abis, two libraries with the same native
// library or asset, and an AAR that needs a newer Android than Tern's
// are errors.
func unpackLibraries(files []androidLibFile, dir, appID string, abis []string) (*libraryBuild, error) {
	if err := os.RemoveAll(dir); err != nil {
		return nil, err
	}
	lb := &libraryBuild{Native: map[string]string{}}
	nativeOwner := map[string]string{}
	assetOwner := map[string]string{}
	var manifests [][]byte
	var packages []string
	for i, f := range files {
		lb.Sources = append(lb.Sources, f.path)
		name := filepath.Base(f.path)
		if strings.HasSuffix(strings.ToLower(name), ".jar") {
			if err := checkJar(f.path); err != nil {
				return nil, fmt.Errorf("%s: %s: %w", f.owner, name, err)
			}
			lb.Jars = append(lb.Jars, f.path)
			continue
		}
		out := filepath.Join(dir, fmt.Sprintf("%02d-%s", i, strings.TrimSuffix(name, filepath.Ext(name))))
		a, err := unpackAppAAR(f.path, out, abis)
		if err != nil {
			return nil, fmt.Errorf("%s: %s: %w", f.owner, name, err)
		}
		lb.Jars = append(lb.Jars, a.jars...)
		if a.res != "" {
			lb.Res = append(lb.Res, a.res)
		}
		for _, so := range sortedKeys(a.native) {
			if path.Base(so) == "libgojni.so" {
				return nil, fmt.Errorf("%s: %s has a native library named libgojni.so, which is the app's Go code", f.owner, name)
			}
			if other, dup := nativeOwner[so]; dup {
				return nil, fmt.Errorf("%s: %s has the native library %s, which %s has too", f.owner, name, so, other)
			}
			nativeOwner[so] = name
			lb.Native[so] = a.native[so]
		}
		for _, as := range sortedKeys(a.assets) {
			if other, dup := assetOwner[as]; dup {
				return nil, fmt.Errorf("%s: %s has the asset %s, which %s has too", f.owner, name, as, other)
			}
			assetOwner[as] = name
			dst := filepath.Join(dir, "assets", filepath.FromSlash(as))
			if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
				return nil, err
			}
			if err := os.Rename(a.assets[as], dst); err != nil {
				return nil, err
			}
			lb.Assets = filepath.Join(dir, "assets")
		}
		root, err := parseManifest(bytes.ReplaceAll(a.manifest, []byte("${applicationId}"), []byte(appID)))
		if err != nil {
			return nil, fmt.Errorf("%s: %s's AndroidManifest.xml: %w", f.owner, name, err)
		}
		for _, k := range root.kids {
			if k.name != "uses-sdk" {
				continue
			}
			if v, err := strconv.Atoi(k.attr("android:minSdkVersion")); err == nil && v > androidMinSDK {
				return nil, fmt.Errorf("%s: %s needs Android API %d (minSdkVersion), and Tern apps run on API %d and newer", f.owner, name, v, androidMinSDK)
			}
		}
		if pkg := root.attr("package"); pkg != "" {
			packages = append(packages, pkg)
		}
		manifests = append(manifests, a.manifest)
	}
	var err error
	if lb.Manifest, err = mergeLibraryManifests(manifests, appID); err != nil {
		return nil, err
	}
	if lb.RPackages, err = readsR(lb.Jars, packages); err != nil {
		return nil, err
	}
	return lb, nil
}

// checkJar checks that a jar is a zip.
func checkJar(file string) error {
	r, err := zip.OpenReader(file)
	if err != nil {
		return fmt.Errorf("not a jar (a zip of classes): %w", err)
	}
	return r.Close()
}

// appAAR is what unpackAppAAR found in an AAR.
type appAAR struct {
	manifest []byte
	jars     []string
	res      string
	// native and assets are the files written, by their name in the APK
	// (lib/<abi>/x.so) and in its assets.
	native, assets map[string]string
}

// unpackAppAAR writes an AAR's classes.jar, libs/*.jar, res/, assets/
// and the native libraries of abis into out. Entries with paths that
// leave out are refused.
func unpackAppAAR(aar, out string, abis []string) (*appAAR, error) {
	r, err := zip.OpenReader(aar)
	if err != nil {
		return nil, fmt.Errorf("not an .aar (a zip): %w", err)
	}
	defer func() { _ = r.Close() }()
	a := &appAAR{native: map[string]string{}, assets: map[string]string{}}
	want := map[string]bool{}
	for _, abi := range abis {
		want[abi] = true
	}
	has := map[string]bool{}
	for _, f := range r.File {
		name := f.Name
		if strings.HasSuffix(name, "/") {
			continue
		}
		clean := path.Clean(name)
		if clean != name || strings.HasPrefix(clean, "../") || path.IsAbs(clean) || strings.Contains(clean, "\\") {
			return nil, fmt.Errorf("the entry %q has an unsafe path", name)
		}
		switch {
		case name == "AndroidManifest.xml":
			if a.manifest, err = readZipFile(f, 1<<20); err != nil {
				return nil, err
			}
		case name == "classes.jar", strings.HasPrefix(name, "libs/") && strings.HasSuffix(name, ".jar") && !strings.Contains(name[5:], "/"):
			dst := filepath.Join(out, filepath.FromSlash(name))
			if err := extract(f, dst); err != nil {
				return nil, err
			}
			a.jars = append(a.jars, dst)
		case strings.HasPrefix(name, "res/"):
			if err := extract(f, filepath.Join(out, filepath.FromSlash(name))); err != nil {
				return nil, err
			}
			a.res = filepath.Join(out, "res")
		case strings.HasPrefix(name, "assets/"):
			dst := filepath.Join(out, filepath.FromSlash(name))
			if err := extract(f, dst); err != nil {
				return nil, err
			}
			a.assets[strings.TrimPrefix(name, "assets/")] = dst
		case strings.HasPrefix(name, "jni/") && strings.HasSuffix(name, ".so"):
			parts := strings.Split(name, "/")
			if len(parts) != 3 {
				continue
			}
			has[parts[1]] = true
			if !want[parts[1]] {
				continue // an ABI the build isn't for
			}
			dst := filepath.Join(out, "jni", parts[1], parts[2])
			if err := extract(f, dst); err != nil {
				return nil, err
			}
			a.native["lib/"+parts[1]+"/"+parts[2]] = dst
		}
	}
	if a.manifest == nil {
		return nil, fmt.Errorf("it has no AndroidManifest.xml: not an .aar")
	}
	if len(has) > 0 {
		var missing, got []string
		for _, abi := range abis {
			if !has[abi] {
				missing = append(missing, abi)
			}
		}
		for abi := range has {
			got = append(got, abi)
		}
		sort.Strings(got)
		if len(missing) > 0 {
			return nil, fmt.Errorf("its native libraries are for %s, not for %s, which the build is for (tern native build -abi)", strings.Join(got, ", "), strings.Join(missing, ", "))
		}
	}
	return a, nil
}
