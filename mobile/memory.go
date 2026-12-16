package mobile

import (
	goruntime "runtime"
	"runtime/debug"
	"runtime/metrics"
	"sync"
	"time"
)

// Memory on a phone is the app's footprint: the pages it has touched and
// not given back. The Go heap keeps freed memory for a while, and grows to
// twice what is live before it collects (GOGC=100), which a server wants
// and a phone app doesn't. So a bridge collects sooner (gcPercent), and a
// moment after a call that allocated a lot, such as mounting a long list,
// it returns what the heap doesn't use to the system (trimmer).

// gcPercent is the GOGC a bridge sets: the heap grows by half of what is
// live before the next collection. Typing and scrolling allocate little,
// so they don't notice; mounting a long list collects more often, on
// other cores.
const gcPercent = 50

// trimAfter is how much a call has to allocate before the heap is
// trimmed, and trimDelay how long after the last such call.
const (
	trimAfter = 4 << 20
	trimDelay = 750 * time.Millisecond
)

var gcOnce sync.Once

// trimmer returns freed memory to the system when the app is idle after
// allocating.
type trimmer struct {
	mu     sync.Mutex
	timer  *time.Timer
	sample [1]metrics.Sample
	last   uint64 // allocated bytes at the last trim
	// Trims counts trims, for tests.
	trims int
}

func newTrimmer() *trimmer {
	gcOnce.Do(func() {
		debug.SetGCPercent(gcPercent)
		// No heap profile: its buckets cost a megabyte or two that an app
		// on a phone has no use for.
		goruntime.MemProfileRate = 0
	})
	t := &trimmer{}
	t.sample[0].Name = "/gc/heap/allocs:bytes"
	t.last = t.allocs()
	return t
}

func (t *trimmer) allocs() uint64 {
	metrics.Read(t.sample[:])
	if t.sample[0].Value.Kind() != metrics.KindUint64 {
		return 0
	}
	return t.sample[0].Value.Uint64()
}

// after is called after each call from the host: if the heap allocated
// trimAfter since the last trim, it trims trimDelay later, unless another
// call comes first, which moves the trim later.
func (t *trimmer) after() {
	if t == nil || t.allocs()-t.last < trimAfter {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.timer == nil {
		t.timer = time.AfterFunc(trimDelay, t.trim)
		return
	}
	t.timer.Reset(trimDelay)
}

func (t *trimmer) trim() {
	debug.FreeOSMemory()
	if t == nil {
		return
	}
	t.mu.Lock()
	t.last = t.allocs()
	t.trims++
	t.mu.Unlock()
}
