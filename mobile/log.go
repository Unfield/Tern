package mobile

import (
	"errors"
	"log"
	"strings"
	"sync/atomic"

	"github.com/Unfield/Tern/native/js"
)

// The app's log: console.log, console.warn and console.error from its
// JavaScript, and the errors the bridge returns to the host, which it
// logs too, with their stack. The host sends it to the system's log
// (SetLog): os_log on iOS, Logcat on Android, in every build, so that a
// release build's errors don't vanish. docs/native/development.md
// (Errors and logs) says how to read it.

// logName is the global the bundle's console calls (@ternkit/tern's
// polyfills): __tern_log(level, message).
const logName = "__tern_log"

var logTo atomic.Pointer[func(level, msg string)]

// SetLog sends the app's log to f: level is debug, info, warn or error.
// The hosts set it before Start; until then, and with nil, lines go to
// Go's log package (standard error).
func SetLog(f func(level, msg string)) {
	if f == nil {
		logTo.Store(nil)
		return
	}
	logTo.Store(&f)
}

// Log writes a line to the app's log.
func Log(level, msg string) {
	if f := logTo.Load(); f != nil {
		(*f)(level, msg)
		return
	}
	log.Printf("tern %s: %s", level, msg)
}

// logHost is the host function behind console: __tern_log(level, msg).
func logHost(args []any) (any, error) {
	if len(args) == 2 {
		level, _ := args[0].(string)
		msg, _ := args[1].(string)
		Log(level, msg)
	}
	return nil, nil
}

// logError logs an error the bridge returns to the host: what it was
// doing, the message and, for a script's exception, the stack.
func logError(what string, err error) {
	var b strings.Builder
	b.WriteString(what)
	b.WriteString(": ")
	b.WriteString(err.Error())
	var se *ScriptError
	if errors.As(err, &se) && se.Stack != "" {
		b.WriteString("\n")
		b.WriteString(se.Stack)
	}
	Log("error", b.String())
}

// logRejections logs the promises of the realm that were rejected and
// that nothing handled, as a browser's console shows them.
func logRejections(r *js.Realm) {
	for _, v := range r.UnhandledRejections() {
		msg := js.ToDisplay(v)
		if o, ok := v.(*js.Object); ok {
			if s, ok := o.Get("stack").(string); ok && s != "" {
				msg += "\n" + s
			}
		}
		Log("error", "Uncaught (in promise) "+msg)
	}
}
