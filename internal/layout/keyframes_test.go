package layout

import (
	"strings"
	"testing"
)

// TestKeyframes: @keyframes that fade or move a box become a spec a
// host plays: iterations and directions made into the values, infinite
// ones looped, rotations alone still a spin.
func TestKeyframes(t *testing.T) {
	css := `
.bar { width: 40px; height: 10px; animation: slide 1.2s ease-in-out infinite }
@keyframes slide { from { translate: -100% 0 } to { translate: 300% 0 } }
.blink { width: 10px; height: 10px; animation: blink 1s step-end infinite }
@keyframes blink { 50% { opacity: 0 } }
.rise { width: 10px; height: 10px; animation: rise 0.2s ease-out }
@keyframes rise { from { opacity: 0; transform: translateY(6px) scale(0.985) } }
.twice { width: 10px; height: 10px; animation: grow 0.5s linear 2 alternate both }
@keyframes grow { to { transform: scale(2) } }
.ring { width: 10px; height: 10px; animation: spin 0.75s linear infinite }
@keyframes spin { to { transform: rotate(1turn) } }
.none { width: 10px; height: 10px; animation: missing 1s }
`
	src := `<html><body><div class="bar"></div><div class="blink"></div><div class="rise"></div><div class="twice"></div><div class="ring"></div><div class="none"></div></body></html>`
	lv := NewLiveMedia(css, "", mustFonts(t), Media{Width: 400, Height: 800})
	body := lv.Lay(liveDoc(t, src), 400, 800).Kids[0].Frame
	var fs []*Frame
	for _, k := range body.Kids {
		if k.Frame != nil {
			fs = append(fs, k.Frame)
		}
	}
	if len(fs) != 6 {
		t.Fatalf("%d frames", len(fs))
	}
	spec := func(i int) string { return fs[i].Animation.Spec(fs[i].W, fs[i].H, false) }

	bar := spec(0)
	if !strings.HasPrefix(bar, "@ inf none;x 1.2 0 -40,") || !strings.HasSuffix(bar, ",120") || strings.Contains(bar, ";y ") {
		t.Errorf("progress bar: %q", bar)
	}
	blink := spec(1)
	vals := strings.Split(strings.Fields(strings.Split(blink, ";")[1])[3], ",")
	if !strings.HasPrefix(blink, "@ inf none;o 1 0 ") || vals[0] != "1" || vals[len(vals)/2+1] != "0" {
		t.Errorf("blink: %q", blink)
	}
	rise := spec(2)
	if !strings.HasPrefix(rise, "@ 1 none;o 0.2 0 0,") || !strings.Contains(rise, ";y 0.2 0 6,") || !strings.Contains(rise, ";sx ") {
		t.Errorf("rise: %q", rise)
	}
	if s := fs[2].Animation.Spec(10, 10, true); strings.Contains(s, ";y ") || !strings.Contains(s, ";o ") {
		t.Errorf("reduced motion keeps only opacity: %q", s)
	}
	twice := spec(3)
	sx := strings.Fields(strings.Split(twice, ";")[1])
	v := strings.Split(sx[3], ",")
	if !strings.HasPrefix(twice, "@ 1 both;sx 1 0 ") || v[0] != "1" || v[len(v)/2] != "2" || v[len(v)-1] != "1" {
		t.Errorf("2 alternate: %q", twice)
	}
	if fs[4].Spin != 0.75 || fs[4].Animation != nil {
		t.Errorf("spinner: spin %v, animation %v", fs[4].Spin, fs[4].Animation)
	}
	if fs[5].Animation != nil {
		t.Errorf("unknown keyframes: %v", fs[5].Animation)
	}
}

func TestParseAnimation(t *testing.T) {
	name, dur, p := parseAnimationFull("slide 1.2s ease-in-out 0.1s 3 alternate-reverse forwards")
	if name != "slide" || dur != 1.2 || p.delay != 0.1 || p.easing != "ease-in-out" || p.count != 3 || p.direction != "alternate-reverse" || p.fill != "forwards" {
		t.Errorf("%q %v %+v", name, dur, p)
	}
	ks := parseKeyframes("50% { opacity: 0 } 0%, 100% { opacity: 1; animation-timing-function: linear }")
	if len(ks) != 3 || ks[0].at != 0 || ks[1].at != 0.5 || ks[2].at != 1 || ks[0].easing != "linear" {
		t.Errorf("%+v", ks)
	}
}
