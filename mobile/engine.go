package mobile

import (
	"errors"
	"fmt"

	"github.com/Unfield/Tern/native/js"
)

// Engine runs an app's bundle: the functions createNativeApp (from
// @ternkit/tern/native) installs as the global __tern_app. A release build runs
// the bundle compiled to Go (RealmEngine); tern native dev runs it in
// QuickJS (package mobile/dev), so a change needs no native rebuild. The
// rest of package mobile, and the host, are the same for both.
type Engine interface {
	// Call calls app[name] with args (strings and numbers) and returns
	// its result, which is JSON. A JavaScript exception is an error.
	Call(name string, args ...any) (string, error)
	// Close frees the engine; it is not called again.
	Close()
}

// AppGlobal is the global the bundle installs the functions the host
// calls as (createNativeApp, createNativeRouter): a name no app's own code
// uses, as an app's module may well have a top-level app.
const AppGlobal = "__tern_app"

// RealmEngine runs a bundle compiled to Go: r is its realm, as the
// compiled package's New returns it.
func RealmEngine(r *js.Realm) (Engine, error) {
	e := &realmEngine{rt: r}
	// For a realm made without SetupRealm: crypto works from now on.
	SetupRealm(r)
	// reportError and queueMicrotask's callbacks report here (Reported).
	r.HostFunc(ReportName, func(args []any) (any, error) {
		s := func(i int) string {
			if i < len(args) {
				v, _ := args[i].(string)
				return v
			}
			return ""
		}
		e.reported = append(e.reported, ReportedError(s(0), s(1), s(2)))
		return nil, nil
	})
	defer logRejections(r)
	err := e.catch(func() {
		r.RunJobs()
		if obj, ok := r.Global.Get(AppGlobal).(*js.Object); ok {
			e.app = obj
		}
	})
	if err != nil {
		return nil, err
	}
	if e.app == nil {
		return nil, errors.New("mobile: the bundle has no global " + AppGlobal + " (createNativeApp from @ternkit/tern/native)")
	}
	return e, nil
}

type realmEngine struct {
	rt  *js.Realm
	app *js.Object
	// reported collects the errors the app reports during a call.
	reported Reported
}

func (e *realmEngine) Call(name string, args ...any) (out string, err error) {
	fn, ok := e.app.Get(name).(*js.Object)
	if !ok {
		return "", fmt.Errorf("mobile: app.%s is not a function", name)
	}
	vals := make([]js.Value, len(args))
	for i, a := range args {
		switch v := a.(type) {
		case int:
			vals[i] = float64(v)
		default:
			vals[i] = v
		}
	}
	e.reported = nil
	err = e.catch(func() {
		out = js.ToString(js.Call(fn, e.app, vals...))
	})
	if err != nil {
		return "", err // the jobs it queued run after the next call
	}
	e.runJobs()
	if len(e.reported) > 0 {
		return out, e.reported
	}
	return out, nil
}

// runJobs runs the promise jobs and microtasks, as a browser's microtask
// checkpoint does: one that throws is reported (see Reported) and the
// rest run. Then the promises that were rejected and that nothing
// handled are reported.
func (e *realmEngine) runJobs() {
	for {
		err := e.catch(e.rt.RunJobs)
		if err == nil {
			break
		}
		e.reported = append(e.reported, err)
	}
	for _, v := range e.rt.UnhandledRejections() {
		se := &ScriptError{Message: js.ToDisplay(v)}
		if o, ok := v.(*js.Object); ok {
			if s, ok := o.Get("stack").(string); ok {
				se.Stack = s
			}
		}
		e.reported = append(e.reported, Rejection(se))
	}
}

func (e *realmEngine) Close() {}

// Bind makes fn the global name: the host function the app's timers and
// fetch call.
func (e *realmEngine) Bind(name string, fn HostFunc) error {
	e.rt.HostFunc(name, fn)
	return nil
}

// catch runs f and turns a JavaScript exception into an error.
func (e *realmEngine) catch(f func()) (err error) {
	mark := e.rt.Mark()
	defer func() {
		r := recover()
		if r != nil {
			e.rt.Unwind(mark) // the calls the panic left
		}
		switch x := r.(type) {
		case nil:
		case *js.Throw:
			se := &ScriptError{Message: js.ToDisplay(x.In(e.rt))}
			if o, ok := x.Value.(*js.Object); ok {
				if s, ok := o.Get("stack").(string); ok {
					se.Stack = s
				}
			}
			err = se
		case error:
			err = x
		default:
			panic(x)
		}
	}()
	f()
	return nil
}

// ScriptError is an exception the app's JavaScript threw.
type ScriptError struct {
	// Message is the error's name and message, such as "TypeError: x is
	// undefined".
	Message string
	// Stack is the call stack, one "at ..." line per frame, in the
	// app's sources where a source map tells.
	Stack string
	// File, Line and Column are where it was thrown in the app's
	// sources, when known (Line 0 otherwise).
	File         string
	Line, Column int
}

func (e *ScriptError) Error() string {
	s := e.Message
	if e.Line > 0 {
		s += fmt.Sprintf(" (%s:%d:%d)", e.File, e.Line, e.Column)
	}
	return s
}
