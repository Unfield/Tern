package mobile

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/Unfield/Tern/mobile/module"
)

// Native modules (ADR 0035, milestone 3; package mobile/module): Go code
// an app calls from JavaScript, with Swift and Java glue for the
// platform's APIs.
//
// JavaScript (@ternkit/tern/device's nativeModule) calls the host
// function:
//
//	"module", id, name, fn, args   run function fn of module name with
//	                               args (a JSON array) on a goroutine;
//	                               its result settles request id like a
//	                               device answer ({"value": …} or
//	                               {"error": name, "message": …})
//	"module.listen", name, event, on
//	                               the app started or stopped listening
//	                               to an event: the module's OnListen
//	                               runs, and the glue hears it
//
// A module's Go code calls its glue with Ctx.Native: Go queues the call,
// and the next Tick sends it as a device patch (Title "module", N a
// negative id, Arg {"module", "method", "args"}). The host answers it
// through Answer, as it answers the web APIs' requests, and the waiting
// goroutine gets the answer. "module.listen" patches (N 0, Arg
// {"module", "event", "on"}) need no answer.
//
// The glue emits events through Emit (Bridge.Emit): to a Go handler the
// module registered for the event (Setup.Handle), else to JavaScript, if
// it listens. Go code emits through Ctx.Emit.

// Event kinds for Tick.
const (
	nativeEvent = "native"        // a call of the glue, for the host
	listenEvent = "module.listen" // a listen change, for the host
	moduleEvent = "module.event"  // an event, for JavaScript
)

// moduleCall is the host function's module calls, which return nothing;
// false for a kind that isn't one.
func (r *runtime) moduleCall(kind string, args []any) bool {
	switch kind {
	case "module":
		id := toInt(arg(args, 1))
		name, _ := arg(args, 2).(string)
		fn, _ := arg(args, 3).(string)
		params, _ := arg(args, 4).(string)
		r.callModule(id, name, fn, params)
		return true
	case "module.listen":
		name, _ := arg(args, 1).(string)
		event, _ := arg(args, 2).(string)
		on, _ := arg(args, 3).(bool)
		r.listen(name, event, on)
		return true
	}
	return false
}

// callModule runs a module's function on a goroutine and answers request
// id with its result.
func (r *runtime) callModule(id int, name, fn, params string) {
	m := module.Lookup(name)
	if m == nil {
		r.push(hostEvent{Kind: deviceEvent, ID: id, Body: errorAnswer(module.Errorf("NotSupportedError",
			"no native module %s: list its package in tern.json's mobile.modules", name))})
		return
	}
	c := module.NewCtx(r.ctx, name, r)
	go func() {
		out, err := m.Call(c, fn, json.RawMessage(params))
		if r.ctx.Err() != nil {
			return
		}
		if err != nil {
			r.push(hostEvent{Kind: deviceEvent, ID: id, Body: errorAnswer(err)})
			return
		}
		if out == nil {
			r.push(hostEvent{Kind: deviceEvent, ID: id, Body: `{}`}) // undefined
			return
		}
		r.push(hostEvent{Kind: deviceEvent, ID: id, Body: `{"value":` + string(out) + `}`})
	}()
}

// errorAnswer is a device answer for err: a module.Error keeps its name.
func errorAnswer(err error) string {
	e := &module.Error{Name: "Error", Message: err.Error()}
	var me *module.Error
	if errors.As(err, &me) {
		e = me
	} else if errors.Is(err, context.Canceled) {
		e = &module.Error{Name: "AbortError", Message: err.Error()}
	}
	b, _ := json.Marshal(e)
	return string(b)
}

// listen records that the app listens to a module's event, or stopped,
// and tells the module and its glue.
func (r *runtime) listen(name, event string, on bool) {
	key := name + "\x00" + event
	r.mu.Lock()
	if on {
		r.listening[key]++
	} else if r.listening[key] > 0 {
		r.listening[key]--
	}
	n := r.listening[key]
	r.mu.Unlock()
	if on && n != 1 || !on && n != 0 {
		return // not the first listener, or not the last
	}
	b, _ := json.Marshal(map[string]any{"module": name, "event": event, "on": on})
	r.push(hostEvent{Kind: listenEvent, Body: string(b)})
	if m := module.Lookup(name); m != nil {
		c := module.NewCtx(r.ctx, name, r)
		// On a goroutine: the hook may call the glue, which answers after
		// a Tick on this thread.
		go m.Listen(c, event, on)
	}
}

// Native is module.Host's: it queues a call of a module's glue for the
// host, which the next Tick sends, and waits for the answer.
func (r *runtime) Native(ctx context.Context, name, method string, args []any) (json.RawMessage, error) {
	b, err := json.Marshal(map[string]any{"module": name, "method": method, "args": args})
	if err != nil {
		return nil, fmt.Errorf("%s.%s: arguments: %w", name, method, err)
	}
	ch := make(chan string, 1)
	r.mu.Lock()
	r.nextNative--
	id := r.nextNative
	r.waiting[id] = ch
	r.mu.Unlock()
	r.push(hostEvent{Kind: nativeEvent, ID: id, Body: string(b)})
	select {
	case answer := <-ch:
		var a struct {
			Value json.RawMessage `json:"value"`
			Error string          `json:"error"`
			Msg   string          `json:"message"`
		}
		if err := json.Unmarshal([]byte(answer), &a); err != nil {
			return nil, fmt.Errorf("%s.%s: the glue's answer: %w", name, method, err)
		}
		if a.Error != "" {
			return nil, &module.Error{Name: a.Error, Message: a.Msg}
		}
		if len(a.Value) == 0 {
			return json.RawMessage("null"), nil
		}
		return a.Value, nil
	case <-ctx.Done():
		r.mu.Lock()
		delete(r.waiting, id)
		r.mu.Unlock()
		return nil, ctx.Err()
	case <-r.ctx.Done():
		r.mu.Lock()
		delete(r.waiting, id)
		r.mu.Unlock()
		return nil, r.ctx.Err()
	}
}

// answerNative delivers the glue's answer to a Go call (a negative id);
// it reports whether one waited.
func (r *runtime) answerNative(id int, answer string) bool {
	if id >= 0 {
		return false
	}
	r.mu.Lock()
	ch := r.waiting[id]
	delete(r.waiting, id)
	r.mu.Unlock()
	if ch != nil {
		ch <- answer
	}
	return true
}

// Emit is module.Host's: an event from a module's Go code, for the app's
// listeners.
func (r *runtime) Emit(name, event string, value any) {
	b, err := json.Marshal(value)
	if err != nil {
		b = []byte("null")
	}
	r.emit(name, event, b)
}

// emit sends an event to JavaScript if it listens.
func (r *runtime) emit(name, event string, value json.RawMessage) {
	r.mu.Lock()
	n := r.listening[name+"\x00"+event]
	r.mu.Unlock()
	if n == 0 {
		return
	}
	if len(value) == 0 {
		value = json.RawMessage("null")
	}
	b, _ := json.Marshal(map[string]any{"module": name, "event": event, "value": value})
	r.push(hostEvent{Kind: moduleEvent, Body: string(b)})
}

// glueEmit is an event from a module's glue: to the module's Go handler
// for it, if it has one, else to JavaScript.
func (r *runtime) glueEmit(name, event, value string) {
	if !json.Valid([]byte(value)) {
		value = "null"
	}
	if m := module.Lookup(name); m != nil && m.Handles(event) {
		c := module.NewCtx(r.ctx, name, r)
		go m.Handle(c, event, json.RawMessage(value))
		return
	}
	r.emit(name, event, json.RawMessage(value))
}

// DataDir is module.Host's.
func (r *runtime) DataDir() string { return r.dataDir }

// Emit delivers an event from a native module's glue (value is JSON) at
// the next Tick: to the module's Go handler for it, or to the app's
// listeners.
func (a *App) Emit(module, event, value string) { a.rt.glueEmit(module, event, value) }

// nativePatch is the patch for a queued call of a module's glue or a
// listen change.
func nativePatch(e hostEvent) Patch {
	if e.Kind == listenEvent {
		return Patch{Op: "device", Title: "module.listen", Arg: e.Body}
	}
	return Patch{Op: "device", N: e.ID, Title: "module", Arg: e.Body}
}
