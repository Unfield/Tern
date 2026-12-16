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
		err := checkImage(filepath.Join(dir, name), true)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want %q", name, err, want)
		}
	}
	if err := checkImage(filepath.Join(dir, "wide.png"), false); err != nil {
		t.Errorf("a splash image needn't be square: %v", err)
	}
}
