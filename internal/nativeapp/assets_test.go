package nativeapp

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	stddraw "image/draw"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func decodeSize(t *testing.T, path string) (image.Image, int, int) {
	t.Helper()
	img, err := loadImage(path)
	if err != nil {
		t.Fatal(err)
	}
	b := img.Bounds()
	return img, b.Dx(), b.Dy()
}

// TestIOSAssets: one 1024-pixel icon becomes every iPhone size, opaque
// (iOS shows no transparency), and the launch screen's colors and image.
func TestIOSAssets(t *testing.T) {
	p := testProject(t, false)
	dir := t.TempDir()
	icon, launch, err := p.iosAssets(dir)
	if err != nil || !icon || !launch {
		t.Fatalf("iosAssets: %v %v %v", icon, launch, err)
	}
	set := filepath.Join(dir, "Assets.xcassets", "AppIcon.appiconset")
	var contents struct {
		Images []struct{ Idiom, Size, Scale, Filename string }
	}
	b, err := os.ReadFile(filepath.Join(set, "Contents.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &contents); err != nil {
		t.Fatal(err)
	}
	if len(contents.Images) != len(iosIcons) {
		t.Fatalf("%d icons, want %d", len(contents.Images), len(iosIcons))
	}
	want := map[string]int{"icon-40.png": 40, "icon-58.png": 58, "icon-60.png": 60, "icon-80.png": 80, "icon-87.png": 87, "icon-120.png": 120, "icon-180.png": 180, "icon-1024.png": 1024}
	for _, im := range contents.Images {
		px, ok := want[im.Filename]
		if !ok {
			t.Errorf("unexpected icon %+v", im)
			continue
		}
		img, w, h := decodeSize(t, filepath.Join(set, im.Filename))
		if w != px || h != px {
			t.Errorf("%s is %d×%d", im.Filename, w, h)
		}
		// The transparent corner is the background, #1e50c8.
		if r, g, bb, a := img.At(0, 0).RGBA(); a != 0xffff || r>>8 != 0x1e || g>>8 != 0x50 || bb>>8 != 0xc8 {
			t.Errorf("%s corner %d %d %d %d, want the icon's background", im.Filename, r>>8, g>>8, bb>>8, a>>8)
		}
	}
	// The splash image is 120 points wide: 120, 240 and 360 pixels.
	for scale, w := range map[int]int{1: 120, 2: 240, 3: 360} {
		_, gw, gh := decodeSize(t, filepath.Join(dir, "Assets.xcassets", "LaunchImage.imageset", "launch@"+string(rune('0'+scale))+"x.png"))
		if gw != w || gh != w/2 {
			t.Errorf("launch@%dx is %d×%d, want %d×%d", scale, gw, gh, w, w/2)
		}
	}
	colors, err := os.ReadFile(filepath.Join(dir, "Assets.xcassets", "LaunchBackground.colorset", "Contents.json"))
	if err != nil {
		t.Fatal(err)
	}
	if s := string(colors); !strings.Contains(s, `"value": "dark"`) || !strings.Contains(s, `"red": "0.957"`) {
		t.Errorf("launch colors:\n%s", s)
	}
}

// TestAndroidRes: the launcher icon at every density, legacy and adaptive,
// and the launch theme before and from Android 12.
func TestAndroidRes(t *testing.T) {
	p := testProject(t, false)
	dir := t.TempDir()
	if err := p.androidRes(dir); err != nil {
		t.Fatal(err)
	}
	res := filepath.Join(dir, "res")
	for _, d := range androidDensities {
		_, w, _ := decodeSize(t, filepath.Join(res, "mipmap-"+d.name, "ic_launcher.png"))
		if want := int(48 * d.scale); w != want {
			t.Errorf("%s icon %d px, want %d", d.name, w, want)
		}
		img, w, _ := decodeSize(t, filepath.Join(res, "mipmap-"+d.name, "ic_launcher_foreground.png"))
		if want := int(108 * d.scale); w != want {
			t.Errorf("%s foreground %d px, want %d", d.name, w, want)
		}
		// Outside the middle 72 dp the foreground is transparent.
		if _, _, _, a := img.At(1, w/2).RGBA(); a != 0 {
			t.Errorf("%s foreground's edge isn't transparent", d.name)
		}
		_, sw, sh := decodeSize(t, filepath.Join(res, "drawable-"+d.name, "tern_splash_image.png"))
		if want := int(120 * d.scale); sw != want || sh != want/2 {
			t.Errorf("%s splash %d×%d", d.name, sw, sh)
		}
	}
	for name, want := range map[string]string{
		"mipmap-anydpi-v26/ic_launcher.xml": "@mipmap/ic_launcher_foreground",
		"values/colors.xml":                 `<color name="tern_splash">#FFF4F5F7</color>`,
		"values-night/colors.xml":           `<color name="tern_splash">#FF101114</color>`,
		"values/themes.xml":                 "@drawable/tern_launch",
		"values-v31/themes.xml":             "android:windowSplashScreenAnimatedIcon",
		"drawable/tern_launch.xml":          "@drawable/tern_splash_image",
	} {
		b, err := os.ReadFile(filepath.Join(res, filepath.FromSlash(name)))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(b), want) {
			t.Errorf("%s lacks %s:\n%s", name, want, b)
		}
	}
}

// TestAndroidBleed: an opaque icon without icon.background is on its
// corner color.
func TestAndroidBleed(t *testing.T) {
	p := testProject(t, false)
	img := image.NewNRGBA(image.Rect(0, 0, 1024, 1024))
	stddraw.Draw(img, img.Bounds(), &image.Uniform{color.NRGBA{58, 76, 224, 255}}, image.Point{}, stddraw.Src)
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(p.AppDir, "opaque.png"), b.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	p.Config.Icon = Icon{Image: "opaque.png"}
	dir := t.TempDir()
	if err := p.androidRes(dir); err != nil {
		t.Fatal(err)
	}
	colors, _ := os.ReadFile(filepath.Join(dir, "res", "values", "colors.xml"))
	if !strings.Contains(string(colors), `<color name="tern_icon_background">#FF3A4CE0</color>`) {
		t.Errorf("colors.xml:\n%s", colors)
	}
}

func TestCheckImage(t *testing.T) {
	dir := t.TempDir()
	testImage(t, filepath.Join(dir, "small.png"), 512, 512)
	testImage(t, filepath.Join(dir, "wide.png"), 1200, 1024)
	_ = os.WriteFile(filepath.Join(dir, "text.png"), []byte("not an image"), 0o644)
	for name, want := range map[string]string{
		"small.png": "at least 1024×1024", "wide.png": "must be square", "text.png": "not a PNG or JPEG", "none.png": "no such file",
	} {
		err := checkImage(filepath.Join(dir, name), 1024)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want %q", name, err, want)
		}
	}
	if err := checkImage(filepath.Join(dir, "wide.png"), 0); err != nil {
		t.Errorf("a splash image needn't be square: %v", err)
	}
}

// solidImage writes a size×size PNG of one color with a transparent
// top-left corner.
func solidImage(t *testing.T, path string, size int, c color.NRGBA) {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	stddraw.Draw(img, img.Bounds(), &image.Uniform{c}, image.Point{}, stddraw.Src)
	stddraw.Draw(img, image.Rect(0, 0, size/10, size/10), &image.Uniform{color.NRGBA{}}, image.Point{}, stddraw.Src)
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, b.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

var (
	darkColor  = color.NRGBA{255, 160, 40, 255}
	tintColor  = color.NRGBA{200, 40, 40, 255}
	smallColor = color.NRGBA{40, 200, 90, 255}
	monoColor  = color.NRGBA{255, 255, 255, 255}
)

// variantProject is testProject with every icon variant.
func variantProject(t *testing.T) *Project {
	t.Helper()
	p := testProject(t, false)
	solidImage(t, filepath.Join(p.AppDir, "assets", "dark.png"), 1024, darkColor)
	solidImage(t, filepath.Join(p.AppDir, "assets", "tinted.png"), 1024, tintColor)
	solidImage(t, filepath.Join(p.AppDir, "assets", "small.png"), 128, smallColor)
	solidImage(t, filepath.Join(p.AppDir, "assets", "mono.png"), 512, monoColor)
	p.Config.Icon.Dark, p.Config.Icon.Tinted = "assets/dark.png", "assets/tinted.png"
	p.Config.Icon.Small, p.Config.Icon.Monochrome = "assets/small.png", "assets/mono.png"
	if err := p.Config.check(p.AppDir); err != nil {
		t.Fatal(err)
	}
	return p
}

// centerColor is the color in the middle of an image.
func centerColor(t *testing.T, path string) color.NRGBA {
	t.Helper()
	img, w, h := decodeSize(t, path)
	return color.NRGBAModel.Convert(img.At(w/2, h/2)).(color.NRGBA)
}

func near(a, b color.NRGBA) bool {
	d := func(x, y uint8) bool { return x-y < 3 || y-x < 3 }
	return d(a.R, b.R) && d(a.G, b.G) && d(a.B, b.B) && d(a.A, b.A)
}

// TestIconNoVariants: without mobile.icon's variants, the icon set and
// the adaptive icon are what they were before there were any.
func TestIconNoVariants(t *testing.T) {
	p := testProject(t, false)
	dir := t.TempDir()
	if _, _, err := p.iosAssets(dir); err != nil {
		t.Fatal(err)
	}
	if err := p.androidRes(dir); err != nil {
		t.Fatal(err)
	}
	set := filepath.Join(dir, "Assets.xcassets", "AppIcon.appiconset")
	b, err := os.ReadFile(filepath.Join(set, "Contents.json"))
	if err != nil {
		t.Fatal(err)
	}
	var want strings.Builder
	want.WriteString("{\n  \"images\": [\n")
	for i, s := range []string{"20x20 2x 40", "20x20 3x 60", "29x29 2x 58", "29x29 3x 87", "40x40 2x 80", "40x40 3x 120", "60x60 2x 120", "60x60 3x 180"} {
		f := strings.Fields(s)
		if i > 0 {
			want.WriteString(",\n")
		}
		want.WriteString("    {\n      \"filename\": \"icon-" + f[2] + ".png\",\n      \"idiom\": \"iphone\",\n      \"scale\": \"" + f[1] + "\",\n      \"size\": \"" + f[0] + "\"\n    }")
	}
	want.WriteString(",\n    {\n      \"filename\": \"icon-1024.png\",\n      \"idiom\": \"ios-marketing\",\n      \"scale\": \"1x\",\n      \"size\": \"1024x1024\"\n    }\n  ],\n" +
		"  \"info\": {\n    \"author\": \"tern\",\n    \"version\": 1\n  }\n}\n")
	if string(b) != want.String() {
		t.Errorf("Contents.json:\n%s\nwant:\n%s", b, want.String())
	}
	es, _ := os.ReadDir(set)
	if len(es) != 9 { // 8 PNGs and Contents.json
		t.Errorf("%d files in the icon set, want 9", len(es))
	}
	xml, _ := os.ReadFile(filepath.Join(dir, "res", "mipmap-anydpi-v26", "ic_launcher.xml"))
	if string(xml) != "<?xml version=\"1.0\" encoding=\"utf-8\"?>\n<!-- Generated by tern native. DO NOT EDIT. -->\n"+
		"<adaptive-icon xmlns:android=\"http://schemas.android.com/apk/res/android\">\n"+
		"    <background android:drawable=\"@color/tern_icon_background\" />\n"+
		"    <foreground android:drawable=\"@mipmap/ic_launcher_foreground\" />\n</adaptive-icon>\n" {
		t.Errorf("ic_launcher.xml:\n%s", xml)
	}
	for _, d := range androidDensities {
		es, _ := os.ReadDir(filepath.Join(dir, "res", "mipmap-"+d.name))
		if len(es) != 2 {
			t.Errorf("mipmap-%s has %d files, want ic_launcher and its foreground", d.name, len(es))
		}
	}
	// The small sizes are the icon (its white middle), not a variant.
	if c := centerColor(t, filepath.Join(set, "icon-40.png")); !near(c, monoColor) {
		t.Errorf("icon-40 center %v", c)
	}
}

// TestIconVariantsIOS: the dark and tinted icons are 1024-pixel
// appearances of the icon set, transparent; the small icon is the 20 and
// 29 point sizes.
func TestIconVariantsIOS(t *testing.T) {
	p := variantProject(t)
	dir := t.TempDir()
	if _, _, err := p.iosAssets(dir); err != nil {
		t.Fatal(err)
	}
	set := filepath.Join(dir, "Assets.xcassets", "AppIcon.appiconset")
	var contents struct {
		Images []struct {
			Idiom, Size, Scale, Filename, Platform string
			Appearances                            []struct{ Appearance, Value string }
		}
	}
	b, _ := os.ReadFile(filepath.Join(set, "Contents.json"))
	if err := json.Unmarshal(b, &contents); err != nil {
		t.Fatal(err)
	}
	if len(contents.Images) != len(iosIcons)+2 {
		t.Fatalf("%d entries:\n%s", len(contents.Images), b)
	}
	for i, value := range []string{"dark", "tinted"} {
		im := contents.Images[len(iosIcons)+i]
		if im.Idiom != "universal" || im.Platform != "ios" || im.Size != "1024x1024" || im.Scale != "" || im.Filename != "icon-"+value+"-1024.png" ||
			len(im.Appearances) != 1 || im.Appearances[0].Appearance != "luminosity" || im.Appearances[0].Value != value {
			t.Errorf("%s entry %+v", value, im)
		}
		img, w, _ := decodeSize(t, filepath.Join(set, im.Filename))
		if w != 1024 {
			t.Errorf("%s is %d px", im.Filename, w)
		}
		if _, _, _, a := img.At(0, 0).RGBA(); a != 0 {
			t.Errorf("%s isn't transparent: no background under a dark or tinted icon", im.Filename)
		}
	}
	if c := centerColor(t, filepath.Join(set, "icon-dark-1024.png")); !near(c, darkColor) {
		t.Errorf("dark center %v", c)
	}
	// The tinted icon is grayscale: 0.299*200 + 0.587*40 + 0.114*40.
	if c := centerColor(t, filepath.Join(set, "icon-tinted-1024.png")); c.R != c.G || c.G != c.B || c.R != 88 {
		t.Errorf("tinted center %v, want gray 88", c)
	}
	for name, small := range map[string]bool{
		"icon-40.png": true, "icon-60.png": true, "icon-58.png": true, "icon-87.png": true,
		"icon-80.png": false, "icon-120.png": false, "icon-180.png": false, "icon-1024.png": false,
	} {
		c := centerColor(t, filepath.Join(set, name))
		if near(c, smallColor) != small {
			t.Errorf("%s center %v, small %v", name, c, small)
		}
		// The small icon is flattened onto the background too.
		img, _, _ := decodeSize(t, filepath.Join(set, name))
		if _, _, _, a := img.At(0, 0).RGBA(); a != 0xffff {
			t.Errorf("%s isn't opaque", name)
		}
	}
}

// TestIconVariantsAndroid: the themed icon's layer, in the foreground's
// 72 dp, and the small icon as the mdpi and hdpi legacy icons.
func TestIconVariantsAndroid(t *testing.T) {
	p := variantProject(t)
	dir := t.TempDir()
	if err := p.androidRes(dir); err != nil {
		t.Fatal(err)
	}
	res := filepath.Join(dir, "res")
	xml, _ := os.ReadFile(filepath.Join(res, "mipmap-anydpi-v26", "ic_launcher.xml"))
	if !strings.Contains(string(xml), "    <foreground android:drawable=\"@mipmap/ic_launcher_foreground\" />\n    <monochrome android:drawable=\"@mipmap/ic_launcher_monochrome\" />\n</adaptive-icon>\n") {
		t.Errorf("ic_launcher.xml:\n%s", xml)
	}
	for _, d := range androidDensities {
		mono := filepath.Join(res, "mipmap-"+d.name, "ic_launcher_monochrome.png")
		img, w, _ := decodeSize(t, mono)
		if want := int(108 * d.scale); w != want {
			t.Errorf("%s monochrome %d px, want %d", d.name, w, want)
		}
		// Transparent outside the 72 dp, and the image inside.
		inner := int(72 * d.scale)
		edge := (w - inner) / 2
		if _, _, _, a := img.At(edge-1, w/2).RGBA(); a != 0 {
			t.Errorf("%s monochrome isn't transparent outside 72 dp", d.name)
		}
		if c := centerColor(t, mono); !near(c, monoColor) {
			t.Errorf("%s monochrome center %v", d.name, c)
		}
		small := d.scale < 2
		if c := centerColor(t, filepath.Join(res, "mipmap-"+d.name, "ic_launcher.png")); near(c, smallColor) != small {
			t.Errorf("%s legacy icon center %v, small %v", d.name, c, small)
		}
		// The adaptive foreground is always the icon.
		if c := centerColor(t, filepath.Join(res, "mipmap-"+d.name, "ic_launcher_foreground.png")); near(c, smallColor) {
			t.Errorf("%s foreground is the small icon", d.name)
		}
	}
}

// TestIconVariantChecks: tern.json's checks of the variants' files, and
// the doctor's of what the build made of them.
func TestIconVariantChecks(t *testing.T) {
	p := variantProject(t)
	c := p.Config
	testImage(t, filepath.Join(p.AppDir, "assets", "wide.png"), 1200, 1024)
	testImage(t, filepath.Join(p.AppDir, "assets", "tiny.png"), 64, 64)
	for _, tc := range []struct {
		set  func(*Icon)
		want string
	}{
		{func(i *Icon) { i.Dark = "assets/none.png" }, `mobile.icon.dark "assets/none.png": no such file`},
		{func(i *Icon) { i.Tinted = "assets/wide.png" }, `mobile.icon.tinted "assets/wide.png": 1200×1024 pixels: an icon must be square`},
		{func(i *Icon) { i.Dark = "assets/small.png" }, "128×128 pixels: an icon must be at least 1024×1024"},
		{func(i *Icon) { i.Small = "assets/tiny.png" }, "mobile.icon.small \"assets/tiny.png\": 64×64 pixels: an icon must be at least 87×87"},
		{func(i *Icon) { i.Monochrome = "assets/small.png" }, "at least 288×288"},
		{func(i *Icon) { i.Monochrome = "tern.json" }, "not a PNG or JPEG"},
		{func(i *Icon) { i.Image = "" }, "mobile.icon.dark needs mobile.icon.image"},
	} {
		cc := c
		tc.set(&cc.Icon)
		if err := cc.check(p.AppDir); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%v, want %q", err, tc.want)
		}
	}
	// The doctor finds the variants the build made, and misses.
	p.Android = true
	if err := p.GenerateNative(); err != nil {
		t.Fatal(err)
	}
	q := *p
	q.Android = false
	if err := q.GenerateNative(); err != nil {
		t.Fatal(err)
	}
	if got := findings(p.storeChecks(true, true, doctorEnv{})); strings.Contains(got, "icon") {
		t.Errorf("generated variants:\n%s", got)
	}
	_ = os.Remove(filepath.Join(p.Dir, "Assets.xcassets", "AppIcon.appiconset", "icon-tinted-1024.png"))
	_ = os.Remove(filepath.Join(p.Dir, "res", "mipmap-hdpi", "ic_launcher_monochrome.png"))
	got := findings(p.storeChecks(true, true, doctorEnv{}))
	for _, want := range []string{"error ios icon: tinted icon (mobile.icon.tinted): missing", "error android icon: mipmap-hdpi themed icon (mobile.icon.monochrome): missing"} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in\n%s", want, got)
		}
	}
}
