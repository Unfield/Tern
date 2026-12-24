package nativeapp

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"image"
	"image/color"
	stddraw "image/draw"
	_ "image/jpeg" // icons and splash images may be JPEGs
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"golang.org/x/image/draw"
)

// The app's icon and launch screen, made from tern.json's mobile.icon and
// mobile.splash in Go: one source image becomes every size iOS's asset
// catalog and Android's resources ask for, with no tool besides the
// build's own.

// checkImage reports whether path is a PNG or JPEG the build can use: for
// an icon (minIcon > 0), square and at least minIcon pixels on a side.
func checkImage(path string, minIcon int) error {
	f, err := os.Open(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return errors.New("no such file (paths are relative to the app's directory)")
		}
		return err
	}
	defer func() { _ = f.Close() }()
	cfg, format, err := image.DecodeConfig(f)
	if err != nil {
		return errors.New("not a PNG or JPEG image")
	}
	if format != "png" && format != "jpeg" {
		return fmt.Errorf("a %s image: use a PNG or JPEG", format)
	}
	if minIcon > 0 {
		if cfg.Width != cfg.Height {
			return fmt.Errorf("%d×%d pixels: an icon must be square", cfg.Width, cfg.Height)
		}
		if cfg.Width < minIcon {
			why := ""
			if minIcon == 1024 {
				why = " (the App Store's size)"
			}
			return fmt.Errorf("%d×%d pixels: an icon must be at least %d×%d%s", cfg.Width, cfg.Height, minIcon, minIcon, why)
		}
	}
	return nil
}

func loadImage(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	img, _, err := image.Decode(f)
	return img, err
}

// parseColor reads #rgb, #rrggbb or #rrggbbaa ("" is def).
func parseColor(s string, def color.NRGBA) color.NRGBA {
	s = strings.TrimPrefix(s, "#")
	if len(s) == 3 {
		s = string([]byte{s[0], s[0], s[1], s[1], s[2], s[2]})
	}
	if len(s) == 6 {
		s += "ff"
	}
	if len(s) != 8 {
		return def
	}
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return def
	}
	return color.NRGBA{R: uint8(v >> 24), G: uint8(v >> 16), B: uint8(v >> 8), A: uint8(v)}
}

var white = color.NRGBA{255, 255, 255, 255}

// scaled returns src scaled to w×h pixels, centered at its size within a
// canvas of cw×ch filled with bg (transparent if bg.A is 0).
func scaled(src image.Image, w, h, cw, ch int, bg color.NRGBA) *image.NRGBA {
	dst := image.NewNRGBA(image.Rect(0, 0, cw, ch))
	if bg.A > 0 {
		stddraw.Draw(dst, dst.Bounds(), &image.Uniform{bg}, image.Point{}, stddraw.Src)
	}
	x, y := (cw-w)/2, (ch-h)/2
	draw.CatmullRom.Scale(dst, image.Rect(x, y, x+w, y+h), src, src.Bounds(), draw.Over, nil)
	return dst
}

// opaque reports whether an image's corners are opaque: a full square.
func opaque(img image.Image) bool {
	b := img.Bounds()
	for _, p := range []image.Point{b.Min, {b.Max.X - 1, b.Min.Y}, {b.Min.X, b.Max.Y - 1}, b.Max.Sub(image.Pt(1, 1))} {
		if _, _, _, a := img.At(p.X, p.Y).RGBA(); a < 0xffff {
			return false
		}
	}
	return true
}

// corner is the mean of an image's corner colors.
func corner(img image.Image) color.NRGBA {
	b := img.Bounds()
	var r, g, bl uint32
	for _, p := range []image.Point{b.Min, {b.Max.X - 1, b.Min.Y}, {b.Min.X, b.Max.Y - 1}, b.Max.Sub(image.Pt(1, 1))} {
		c := color.NRGBAModel.Convert(img.At(p.X, p.Y)).(color.NRGBA)
		r, g, bl = r+uint32(c.R), g+uint32(c.G), bl+uint32(c.B)
	}
	return color.NRGBA{uint8(r / 4), uint8(g / 4), uint8(bl / 4), 255}
}

func writePNG(path string, img image.Image) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	var b bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestCompression}
	if err := enc.Encode(&b, img); err != nil {
		return err
	}
	return writeIfChanged(path, b.Bytes())
}

func writeJSON(path string, v any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return writeIfChanged(path, append(b, '\n'))
}

// iosIcons are the iPhone's icon sizes: points and scales, and the App
// Store's.
var iosIcons = []struct {
	idiom string
	pt    float64
	scale int
}{
	{"iphone", 20, 2}, {"iphone", 20, 3},
	{"iphone", 29, 2}, {"iphone", 29, 3},
	{"iphone", 40, 2}, {"iphone", 40, 3},
	{"iphone", 60, 2}, {"iphone", 60, 3},
	{"ios-marketing", 1024, 1},
}

// smallPt is the size, in points, below which iOS uses mobile.icon.small:
// 20 (notifications) and 29 (Settings), but not 40 (Spotlight) or 60
// (the home screen). Their pixel sizes (40, 58, 60, 87) are none of the
// larger icons', so the files keep their names.
const smallPt = 40

// smallMin and monochromeMin are the fewest pixels on a side
// mobile.icon.small and mobile.icon.monochrome need: the largest icon
// each becomes (iOS's 29 points at 3x; Android's 72 dp at xxxhdpi).
const (
	smallMin      = 87
	monochromeMin = 288
)

// grayscale turns img's colors to their luminance, keeping alpha.
func grayscale(img *image.NRGBA) {
	for i := 0; i+3 < len(img.Pix); i += 4 {
		r, g, b := float64(img.Pix[i]), float64(img.Pix[i+1]), float64(img.Pix[i+2])
		y := uint8(math.Round(0.299*r + 0.587*g + 0.114*b))
		img.Pix[i], img.Pix[i+1], img.Pix[i+2] = y, y, y
	}
}

// macIcons are the Mac's icon sizes (Mac Catalyst): points, at 1x and 2x.
var macIcons = []float64{16, 32, 128, 256, 512}

// macIcon is a Mac app's icon at px pixels: as macOS draws its own, a
// rounded square (the icon flattened onto its background) with a
// transparent margin, 824 of 1024 pixels wide.
func macIcon(src image.Image, px int, bg color.NRGBA) *image.NRGBA {
	inner := int(math.Round(float64(px) * 824 / 1024))
	sq := scaled(src, inner, inner, inner, inner, bg)
	r := float64(inner) * 185.4 / 824
	dst := image.NewNRGBA(image.Rect(0, 0, px, px))
	off := (px - inner) / 2
	for y := 0; y < inner; y++ {
		for x := 0; x < inner; x++ {
			a := roundedCover(float64(x)+0.5, float64(y)+0.5, float64(inner), r)
			if a <= 0 {
				continue
			}
			c := sq.NRGBAAt(x, y)
			c.A = uint8(math.Round(float64(c.A) * a))
			dst.SetNRGBA(x+off, y+off, c)
		}
	}
	return dst
}

// roundedCover is how much of the pixel at (x, y) a w-wide square with
// corners of radius r covers, 0 to 1 (antialiased by distance).
func roundedCover(x, y, w, r float64) float64 {
	cx, cy := math.Min(math.Max(x, r), w-r), math.Min(math.Max(y, r), w-r)
	d := math.Hypot(x-cx, y-cy)
	return math.Min(math.Max(r-d+0.5, 0), 1)
}

// catalogInfo is an asset catalog's Contents.json "info".
var catalogInfo = map[string]any{"author": "tern", "version": 1}

// iosAssets writes the app's asset catalog (Assets.xcassets in dir): the
// icon at every iPhone size, flattened onto its background since iOS shows
// no transparency, and the launch screen's color and image. It reports
// whether there is an icon and a launch image.
func (p *Project) iosAssets(dir string) (icon, launch bool, err error) {
	c := p.Config
	cat := filepath.Join(dir, "Assets.xcassets")
	if err := writeJSON(filepath.Join(cat, "Contents.json"), map[string]any{"info": catalogInfo}); err != nil {
		return false, false, err
	}
	if c.Icon.Image != "" {
		src, err := loadImage(filepath.Join(p.AppDir, c.Icon.Image))
		if err != nil {
			return false, false, fmt.Errorf("mobile.icon: %w", err)
		}
		small := src
		if c.Icon.Small != "" {
			if small, err = loadImage(filepath.Join(p.AppDir, c.Icon.Small)); err != nil {
				return false, false, fmt.Errorf("mobile.icon.small: %w", err)
			}
		}
		bg := parseColor(c.Icon.Background, white)
		bg.A = 255
		var images []map[string]any
		for _, s := range iosIcons {
			px := int(math.Round(s.pt * float64(s.scale)))
			name := fmt.Sprintf("icon-%d.png", px)
			img := src
			if s.pt < smallPt {
				img = small
			}
			if err := writePNG(filepath.Join(cat, "AppIcon.appiconset", name), scaled(img, px, px, px, px, bg)); err != nil {
				return false, false, err
			}
			pt := strconv.FormatFloat(s.pt, 'f', -1, 64)
			images = append(images, map[string]any{"idiom": s.idiom, "size": pt + "x" + pt, "scale": fmt.Sprintf("%dx", s.scale), "filename": name})
		}
		// iOS 18's dark and tinted icons: one 1024-pixel image each, as
		// Xcode writes them, which iOS scales to every size. Both keep
		// their transparency: the system draws the background.
		for _, v := range []struct{ appearance, file string }{{"dark", c.Icon.Dark}, {"tinted", c.Icon.Tinted}} {
			if v.file == "" {
				continue
			}
			img, err := loadImage(filepath.Join(p.AppDir, v.file))
			if err != nil {
				return false, false, fmt.Errorf("mobile.icon.%s: %w", v.appearance, err)
			}
			out := scaled(img, 1024, 1024, 1024, 1024, color.NRGBA{})
			if v.appearance == "tinted" {
				grayscale(out)
			}
			name := "icon-" + v.appearance + "-1024.png"
			if err := writePNG(filepath.Join(cat, "AppIcon.appiconset", name), out); err != nil {
				return false, false, err
			}
			images = append(images, map[string]any{
				"appearances": []map[string]string{{"appearance": "luminosity", "value": v.appearance}},
				"filename":    name, "idiom": "universal", "platform": "ios", "size": "1024x1024",
			})
		}
		if p.Mac {
			for _, pt := range macIcons {
				for _, scale := range []int{1, 2} {
					px := int(pt) * scale
					name := fmt.Sprintf("mac-%d.png", px)
					if err := writePNG(filepath.Join(cat, "AppIcon.appiconset", name), macIcon(src, px, bg)); err != nil {
						return false, false, err
					}
					sz := strconv.Itoa(int(pt))
					images = append(images, map[string]any{"idiom": "mac", "size": sz + "x" + sz, "scale": fmt.Sprintf("%dx", scale), "filename": name})
				}
			}
		}
		if err := writeJSON(filepath.Join(cat, "AppIcon.appiconset", "Contents.json"), map[string]any{"images": images, "info": catalogInfo}); err != nil {
			return false, false, err
		}
		icon = true
	}
	// The launch screen's background, light and dark.
	col := func(s string) map[string]any {
		v := parseColor(s, white)
		f := func(x uint8) string { return fmt.Sprintf("%.3f", float64(x)/255) }
		return map[string]any{"color-space": "srgb", "components": map[string]string{"red": f(v.R), "green": f(v.G), "blue": f(v.B), "alpha": f(v.A)}}
	}
	colors := []map[string]any{{"idiom": "universal", "color": col(c.Splash.Background)}}
	if c.Splash.DarkBackground != "" {
		colors = append(colors, map[string]any{"idiom": "universal", "color": col(c.Splash.DarkBackground),
			"appearances": []map[string]string{{"appearance": "luminosity", "value": "dark"}}})
	}
	if err := writeJSON(filepath.Join(cat, "LaunchBackground.colorset", "Contents.json"), map[string]any{"colors": colors, "info": catalogInfo}); err != nil {
		return false, false, err
	}
	if c.Splash.Image != "" {
		src, err := loadImage(filepath.Join(p.AppDir, c.Splash.Image))
		if err != nil {
			return false, false, fmt.Errorf("mobile.splash.image: %w", err)
		}
		b := src.Bounds()
		var images []map[string]string
		for scale := 1; scale <= 3; scale++ {
			w := int(math.Round(c.Splash.ImageWidth * float64(scale)))
			h := max(1, int(math.Round(float64(w)*float64(b.Dy())/float64(b.Dx()))))
			name := fmt.Sprintf("launch@%dx.png", scale)
			if err := writePNG(filepath.Join(cat, "LaunchImage.imageset", name), scaled(src, w, h, w, h, color.NRGBA{})); err != nil {
				return false, false, err
			}
			images = append(images, map[string]string{"idiom": "universal", "scale": fmt.Sprintf("%dx", scale), "filename": name})
		}
		if err := writeJSON(filepath.Join(cat, "LaunchImage.imageset", "Contents.json"), map[string]any{"images": images, "info": catalogInfo}); err != nil {
			return false, false, err
		}
		launch = true
	}
	return icon, launch, nil
}

// androidDensities are Android's screen densities and their scale.
var androidDensities = []struct {
	name  string
	scale float64
}{{"mdpi", 1}, {"hdpi", 1.5}, {"xhdpi", 2}, {"xxhdpi", 3}, {"xxxhdpi", 4}}

// androidRes writes the app's resources (res/ in dir): the launcher icon
// at every density, as a legacy icon and as an adaptive icon (Android 8
// and newer), and
// the launch theme: the splash background and image before Android 12
// (a window background) and from Android 12 on (the splash screen API).
func (p *Project) androidRes(dir string) error {
	c := p.Config
	res := filepath.Join(dir, "res")
	if err := os.RemoveAll(res); err != nil {
		return err
	}
	hex := func(v color.NRGBA) string { return fmt.Sprintf("#%02X%02X%02X%02X", v.A, v.R, v.G, v.B) }
	iconBG := parseColor(c.Icon.Background, white)
	iconBG.A = 255
	splashBG := parseColor(c.Splash.Background, white)
	colors := fmt.Sprintf("<?xml version=\"1.0\" encoding=\"utf-8\"?>\n<!-- Generated by tern native. DO NOT EDIT. -->\n<resources>\n    <color name=\"tern_icon_background\">%s</color>\n    <color name=\"tern_splash\">%s</color>\n</resources>\n", hex(iconBG), hex(splashBG))
	files := map[string]string{"values/colors.xml": colors}
	if c.Splash.DarkBackground != "" {
		files["values-night/colors.xml"] = fmt.Sprintf("<?xml version=\"1.0\" encoding=\"utf-8\"?>\n<!-- Generated by tern native. DO NOT EDIT. -->\n<resources>\n    <color name=\"tern_splash\">%s</color>\n</resources>\n",
			hex(parseColor(c.Splash.DarkBackground, white)))
	}
	if c.Icon.Image != "" {
		src, err := loadImage(filepath.Join(p.AppDir, c.Icon.Image))
		if err != nil {
			return fmt.Errorf("mobile.icon: %w", err)
		}
		// The adaptive icon's foreground is the icon in the 72 dp the mask
		// shows, on icon.background; an opaque icon without one (a square
		// like iOS's) is on its own corner color, so a mask wider than the
		// circle (a squircle) shows no seam.
		if c.Icon.Background == "" && opaque(src) {
			iconBG = corner(src)
			files["values/colors.xml"] = strings.Replace(colors, hex(white), hex(iconBG), 1)
		}
		// mobile.icon.small is the legacy icon at mdpi and hdpi (48 and 72
		// pixels); mobile.icon.monochrome is Android 13's themed icon.
		small, mono := src, image.Image(nil)
		if c.Icon.Small != "" {
			if small, err = loadImage(filepath.Join(p.AppDir, c.Icon.Small)); err != nil {
				return fmt.Errorf("mobile.icon.small: %w", err)
			}
		}
		if c.Icon.Monochrome != "" {
			if mono, err = loadImage(filepath.Join(p.AppDir, c.Icon.Monochrome)); err != nil {
				return fmt.Errorf("mobile.icon.monochrome: %w", err)
			}
		}
		for _, d := range androidDensities {
			px := int(math.Round(48 * d.scale))
			legacy := src
			if d.scale < 2 {
				legacy = small
			}
			if err := writePNG(filepath.Join(res, "mipmap-"+d.name, "ic_launcher.png"), scaled(legacy, px, px, px, px, iconBG)); err != nil {
				return err
			}
			// The adaptive icon's layers are 108 dp, of which the mask
			// shows the middle 72.
			canvas := int(math.Round(108 * d.scale))
			inner := int(math.Round(72 * d.scale))
			if err := writePNG(filepath.Join(res, "mipmap-"+d.name, "ic_launcher_foreground.png"), scaled(src, inner, inner, canvas, canvas, color.NRGBA{})); err != nil {
				return err
			}
			if mono != nil {
				if err := writePNG(filepath.Join(res, "mipmap-"+d.name, "ic_launcher_monochrome.png"), scaled(mono, inner, inner, canvas, canvas, color.NRGBA{})); err != nil {
					return err
				}
			}
		}
		monochrome := ""
		if mono != nil {
			monochrome = "    <monochrome android:drawable=\"@mipmap/ic_launcher_monochrome\" />\n"
		}
		files["mipmap-anydpi-v26/ic_launcher.xml"] = "<?xml version=\"1.0\" encoding=\"utf-8\"?>\n<!-- Generated by tern native. DO NOT EDIT. -->\n" +
			"<adaptive-icon xmlns:android=\"http://schemas.android.com/apk/res/android\">\n" +
			"    <background android:drawable=\"@color/tern_icon_background\" />\n" +
			"    <foreground android:drawable=\"@mipmap/ic_launcher_foreground\" />\n" + monochrome + "</adaptive-icon>\n"
	}
	// The launch theme. Before Android 12 the window's background is the
	// splash: the color with the image in its middle. From 12 on the
	// system draws its splash screen from the theme: the color and the
	// image as its icon (in a 288 dp square, of which a circle of 192 dp
	// shows), or else the app's icon.
	splashImage := c.Splash.Image != ""
	if splashImage {
		src, err := loadImage(filepath.Join(p.AppDir, c.Splash.Image))
		if err != nil {
			return fmt.Errorf("mobile.splash.image: %w", err)
		}
		b := src.Bounds()
		for _, d := range androidDensities {
			w := int(math.Round(c.Splash.ImageWidth * d.scale))
			h := max(1, int(math.Round(float64(w)*float64(b.Dy())/float64(b.Dx()))))
			if err := writePNG(filepath.Join(res, "drawable-"+d.name, "tern_splash_image.png"), scaled(src, w, h, w, h, color.NRGBA{})); err != nil {
				return err
			}
			// The icon of Android 12's splash: the image fit into the
			// circle's inscribed square (136 dp) in the middle of 288 dp.
			canvas := int(math.Round(288 * d.scale))
			box := 136 * d.scale
			k := math.Min(box/float64(b.Dx()), box/float64(b.Dy()))
			iw, ih := max(1, int(math.Round(float64(b.Dx())*k))), max(1, int(math.Round(float64(b.Dy())*k)))
			if err := writePNG(filepath.Join(res, "drawable-"+d.name, "tern_splash_icon.png"), scaled(src, iw, ih, canvas, canvas, color.NRGBA{})); err != nil {
				return err
			}
		}
		files["drawable/tern_launch.xml"] = "<?xml version=\"1.0\" encoding=\"utf-8\"?>\n<!-- Generated by tern native. DO NOT EDIT. -->\n" +
			"<layer-list xmlns:android=\"http://schemas.android.com/apk/res/android\">\n" +
			"    <item android:drawable=\"@color/tern_splash\" />\n" +
			"    <item android:gravity=\"center\" android:drawable=\"@drawable/tern_splash_image\" />\n</layer-list>\n"
	}
	launch := "@color/tern_splash"
	if splashImage {
		launch = "@drawable/tern_launch"
	}
	parent := "@android:style/Theme.DeviceDefault.Light.NoActionBar"
	if c.Appearance == "dark" {
		// mobile.appearance: the window starts dark.
		parent = "@android:style/Theme.DeviceDefault.NoActionBar"
	}
	// mobile.tint is the accent of what the platform draws: the text
	// fields' cursor and handles, and the host's dialogs, pickers and
	// menus (TernHost.dialogTheme and themed), in both schemes.
	accent, tinted := "", ""
	if c.Tint != "" {
		accent = fmt.Sprintf("        <item name=\"android:colorAccent\">%[1]s</item>\n        <item name=\"android:colorControlActivated\">%[1]s</item>\n", hex(parseColor(c.Tint, white)))
		for _, s := range [][2]string{
			{"TernDialog", "@android:style/Theme.DeviceDefault.Light.Dialog.Alert"},
			{"TernDialogDark", "@android:style/Theme.DeviceDefault.Dialog.Alert"},
			{"TernThemed", "@android:style/Theme.DeviceDefault.Light"},
			{"TernThemedDark", "@android:style/Theme.DeviceDefault"},
		} {
			tinted += fmt.Sprintf("    <style name=\"%s\" parent=\"%s\">\n%s    </style>\n", s[0], s[1], accent)
		}
	}
	files["values/themes.xml"] = fmt.Sprintf("<?xml version=\"1.0\" encoding=\"utf-8\"?>\n<!-- Generated by tern native. DO NOT EDIT. -->\n<resources>\n"+
		"    <style name=\"TernTheme\" parent=\"%s\">\n        <item name=\"android:windowBackground\">%s</item>\n%s    </style>\n%s</resources>\n", parent, launch, accent, tinted)
	v31 := fmt.Sprintf("<?xml version=\"1.0\" encoding=\"utf-8\"?>\n<!-- Generated by tern native. DO NOT EDIT. -->\n<resources>\n"+
		"    <style name=\"TernTheme\" parent=\"%s\">\n        <item name=\"android:windowBackground\">@color/tern_splash</item>\n"+
		"        <item name=\"android:windowSplashScreenBackground\">@color/tern_splash</item>\n%s", parent, accent)
	if splashImage {
		v31 += "        <item name=\"android:windowSplashScreenAnimatedIcon\">@drawable/tern_splash_icon</item>\n"
	}
	files["values-v31/themes.xml"] = v31 + "    </style>\n</resources>\n"
	if lc := p.localeConfig(); lc != "" {
		files["xml/locales_config.xml"] = lc
	}
	if c.Android.FCM != nil && !p.Dev {
		// The Firebase app, for FirebaseInitProvider (firebase.go).
		files["values/tern_firebase.xml"] = firebaseValues(c.Android.FCM)
	}
	for name, body := range files {
		path := filepath.Join(res, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			return err
		}
	}
	return nil
}

// localeConfig is res/xml/locales_config.xml for the app's languages
// (mobile.locales, src/locales), which the manifest names as its
// android:localeConfig: Android 13 and later offer them in the app's
// language setting. "" for none, and for the dev host.
func (p *Project) localeConfig() string {
	if p.Dev || len(p.Config.Locales) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("<?xml version=\"1.0\" encoding=\"utf-8\"?>\n<!-- Generated by tern native. DO NOT EDIT. -->\n")
	b.WriteString("<locale-config xmlns:android=\"http://schemas.android.com/apk/res/android\">\n")
	for _, l := range p.Config.Locales {
		fmt.Fprintf(&b, "    <locale android:name=\"%s\" />\n", html.EscapeString(l))
	}
	b.WriteString("</locale-config>\n")
	return b.String()
}
