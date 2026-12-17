package mobile

import (
	"encoding/json"
	"math"
)

// ResizeObserver and IntersectionObserver: the app's JavaScript asks to
// observe an element (the host function's "observe"), and after each
// layout, and after each scroll for intersections, Go tells it about
// those that changed with an event in the next Tick.

// observation is one observer's interest in one element.
type observation struct {
	node int
	// resize: true for a ResizeObserver, false for an IntersectionObserver.
	resize bool
	// root is an IntersectionObserver's root element (0: the viewport),
	// margin its rootMargin (top, right, bottom, left, in pixels) and
	// thresholds its ratios.
	root       int
	margin     [4]float64
	thresholds []float64
	// sent: the last state the app was told: a size, or the number of
	// thresholds the ratio reached and whether it intersects.
	sent    bool
	w, h    float64
	reached int
	in      bool
}

// observeOptions is what "observe" takes for an IntersectionObserver.
type observeOptions struct {
	Root       int       `json:"root"`
	Margin     []float64 `json:"margin"`
	Thresholds []float64 `json:"thresholds"`
}

// observe starts (on) or stops observation key of element node.
func (a *App) observe(key, node int, kind, options string) {
	if kind == "" {
		delete(a.observed, key)
		return
	}
	o := &observation{node: node, resize: kind == "resize"}
	if !o.resize {
		var opt observeOptions
		_ = json.Unmarshal([]byte(options), &opt)
		o.root = opt.Root
		switch len(opt.Margin) {
		case 1:
			o.margin = [4]float64{opt.Margin[0], opt.Margin[0], opt.Margin[0], opt.Margin[0]}
		case 2:
			o.margin = [4]float64{opt.Margin[0], opt.Margin[1], opt.Margin[0], opt.Margin[1]}
		case 3:
			o.margin = [4]float64{opt.Margin[0], opt.Margin[1], opt.Margin[2], opt.Margin[1]}
		case 4:
			o.margin = [4]float64(opt.Margin)
		}
		o.thresholds = opt.Thresholds
		if len(o.thresholds) == 0 {
			o.thresholds = []float64{0}
		}
	}
	// The first answer comes after the layout that ends the call.
	a.observed[key] = o
}

// observeEvent is what an observer hears: a resize's border box (W, H)
// and content box (CW, CH), or an intersection's target (X, Y, W, H),
// root and ratio.
type observeEvent struct {
	W     float64     `json:"w"`
	H     float64     `json:"h"`
	CW    float64     `json:"cw,omitempty"`
	CH    float64     `json:"ch,omitempty"`
	X     float64     `json:"x,omitempty"`
	Y     float64     `json:"y,omitempty"`
	In    bool        `json:"in,omitempty"`
	Ratio float64     `json:"ratio,omitempty"`
	Root  *[4]float64 `json:"root,omitempty"`
}

// checkObservers tells the app about the observed elements that changed
// size, or crossed a threshold of visibility; scrolled says only a
// scroll happened (sizes can't have changed).
func (a *App) checkObservers(scrolled bool) {
	if len(a.observed) == 0 {
		return
	}
	for key, o := range a.observed {
		if o.resize && scrolled {
			continue
		}
		n := a.nodes[o.node]
		if n == nil {
			continue
		}
		var ev observeEvent
		if o.resize {
			m, ok := a.metrics(n)
			if !ok {
				m = boxMetrics{}
			}
			if o.sent && m.W == o.w && m.H == o.h {
				continue
			}
			o.sent, o.w, o.h = true, m.W, m.H
			ev = observeEvent{W: m.W, H: m.H, CW: m.CW, CH: m.CH}
			if sc, path := a.framed(n); sc != nil && path != nil {
				if f := path[len(path)-1]; f.Look != nil {
					ev.CW = round(math.Max(0, m.CW-f.Padding[1]-f.Padding[3]))
					ev.CH = round(math.Max(0, m.CH-f.Padding[0]-f.Padding[2]))
				}
			}
		} else {
			r, ok := a.clientRect(n)
			root := rect{0, 0, a.width, a.viewH()}
			if o.root != 0 {
				if rr, ok := a.clientRect(a.nodes[o.root]); ok {
					root = rr
				}
			}
			root = rect{root[0] - o.margin[3], root[1] - o.margin[0], root[2] + o.margin[1], root[3] + o.margin[2]}
			ratio, in := 0.0, false
			if ok {
				c := r.cut(root)
				if c[2] >= c[0] && c[3] >= c[1] {
					in = true
					if area := (r[2] - r[0]) * (r[3] - r[1]); area > 0 {
						ratio = (c[2] - c[0]) * (c[3] - c[1]) / area
					} else {
						ratio = 1
					}
				}
			}
			reached := 0
			for _, t := range o.thresholds {
				if in && ratio >= t {
					reached++
				}
			}
			if o.sent && reached == o.reached && in == o.in {
				continue
			}
			o.sent, o.reached, o.in = true, reached, in
			ev = observeEvent{X: round(r[0]), Y: round(r[1]), W: round(r[2] - r[0]), H: round(r[3] - r[1]), In: in, Ratio: math.Round(ratio*1000) / 1000}
			rb := [4]float64{round(root[0]), round(root[1]), round(root[2] - root[0]), round(root[3] - root[1])}
			ev.Root = &rb
		}
		b, _ := json.Marshal(ev)
		kind := "intersect"
		if o.resize {
			kind = "resize"
		}
		a.rt.push(hostEvent{Kind: kind, ID: key, Body: string(b)})
	}
}

// observeCall is the host function's "observe": key, node, kind
// ("resize", "intersect", or "" to stop) and options (JSON).
func (a *App) observeCall(args []any) {
	kind, _ := arg(args, 3).(string)
	options, _ := arg(args, 4).(string)
	a.observe(toInt(arg(args, 1)), toInt(arg(args, 2)), kind, options)
}
