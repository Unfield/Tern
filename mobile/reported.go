package mobile

import (
	"errors"
	"fmt"
	"strings"
)

// Errors the app's JavaScript reports without stopping, as a browser
// reports an uncaught exception and goes on: an exception in an event
// handler or an effect, in a microtask, a promise that is rejected and
// that nothing handles. The call that ran them returns its result all
// the same, so that what the app did before the error shows, and later
// events work. The bridge logs them and passes the first to the host as
// an error patch: the dev host shows it on its red screen, a release
// build has it in the device's log only. Both engines report the same
// errors (RealmEngine; mobile/dev's QuickJS engine).

// ReportName is the global function the bundle's reportError calls
// (@ternkit/tern's native web APIs, and the engines' queueMicrotask):
// __tern_report_error(name, message, stack).
const ReportName = "__tern_report_error"

// Reported is what an engine's Call returns as its error when the call
// returned its result and the app reported errors meanwhile: they are
// *ScriptErrors, in order.
type Reported []error

func (r Reported) Error() string {
	if len(r) == 1 {
		return r[0].Error()
	}
	var b strings.Builder
	for i, e := range r {
		if i > 0 {
			b.WriteString("; ")
		}
		b.WriteString(e.Error())
	}
	return b.String()
}

// rejectionPrefix starts the message of an unhandled rejection, as a
// browser's console shows it.
const rejectionPrefix = "Uncaught (in promise) "

// ReportedError makes the ScriptError of a reported exception: name and
// message as JavaScript has them (name empty for a value thrown that
// isn't an Error), and its stack.
func ReportedError(name, message, stack string) *ScriptError {
	se := &ScriptError{Message: message, Stack: stack}
	if name != "" {
		se.Message = name + ": " + message
	}
	return se
}

// Rejection marks err, an unhandled rejection's reason, as one.
func Rejection(err error) error {
	var se *ScriptError
	if errors.As(err, &se) && !strings.HasPrefix(se.Message, rejectionPrefix) {
		c := *se
		c.Message = rejectionPrefix + c.Message
		return &c
	}
	return err
}

// FormatError describes an error for the dev host's error screen and
// tern native dev's terminal: the message, where it was thrown and the
// stack.
func FormatError(err error) string {
	var se *ScriptError
	if !errors.As(err, &se) {
		return err.Error()
	}
	var b strings.Builder
	b.WriteString(se.Message)
	if se.Line > 0 {
		fmt.Fprintf(&b, "\n\n%s:%d:%d", se.File, se.Line, se.Column)
	}
	if se.Stack != "" {
		b.WriteString("\n\n")
		b.WriteString(se.Stack)
	}
	return b.String()
}
