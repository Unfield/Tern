package dev

import (
	"reflect"
	"unsafe"

	"modernc.org/libc"
	lib "modernc.org/libquickjs"
	"modernc.org/quickjs"
)

// QuickJS reports a promise rejected without a handler, and one that got
// a handler later, to the runtime's promise rejection tracker
// (JS_SetHostPromiseRejectionTracker), which modernc.org/quickjs doesn't
// set or expose. trackRejections sets one on vm's runtime that calls the
// prelude's __tern_rejection(promise, reason, handled), which keeps the
// promises that have no handler until the jobs ran (Engine.jobs).
//
// The runtime is found through the VM's context, an unexported field:
// if a version of the package has none, rejections aren't tracked, as
// before, and nothing else changes.
func trackRejections(vm *quickjs.VM) {
	f := reflect.ValueOf(vm).Elem().FieldByName("cContext")
	if !f.IsValid() || f.Kind() != reflect.Uintptr || f.Uint() == 0 {
		return
	}
	ctx := uintptr(f.Uint())
	tls := libc.NewTLS()
	defer tls.Close()
	lib.XJS_SetHostPromiseRejectionTracker(tls, lib.XJS_GetRuntime(tls, ctx), funcPointer(rejectionTracker), 0)
}

// funcPointer is a Go function as the transpiled C calls a function
// pointer, as modernc.org/quickjs passes its interrupt handler.
func funcPointer(f any) uintptr {
	type iface [2]uintptr
	return (*iface)(unsafe.Pointer(&f))[1]
}

// rejectionName is the function's name in C's memory, which C may read
// as it likes (strlen reads words, past a Go allocation's end).
var rejectionName = func() uintptr {
	p, err := libc.CString("__tern_rejection")
	if err != nil {
		panic(err)
	}
	return p
}()

// rejectionTracker is the tracker: JSHostPromiseRejectionTracker(ctx,
// promise, reason, is_handled, opaque). It calls the prelude's function
// with the promise, the reason and whether it is handled now; the values
// stay the engine's (the call takes no reference).
func rejectionTracker(tls *libc.TLS, ctx uintptr, promise, reason lib.TJSValue, handled int32, _ uintptr) {
	if lib.XJS_HasException(tls, ctx) != 0 {
		return // an exception on its way: leave it alone
	}
	global := lib.XJS_GetGlobalObject(tls, ctx)
	defer lib.XFreeValue(tls, ctx, global)
	fn := lib.XJS_GetPropertyStr(tls, ctx, global, rejectionName)
	defer lib.XFreeValue(tls, ctx, fn)
	if lib.XJS_IsFunction(tls, ctx, fn) == 0 {
		return
	}
	// The arguments in C's memory, which C reads as it likes and which
	// doesn't move.
	size := int(unsafe.Sizeof([3]lib.TJSValue{}))
	argv := tls.Alloc(size)
	defer tls.Free(size)
	*(*[3]lib.TJSValue)(unsafe.Add(nil, argv)) = [3]lib.TJSValue{promise, reason, lib.XNewInt32(tls, ctx, handled)}
	r := lib.XJS_Call(tls, ctx, fn, global, 3, argv)
	lib.XFreeValue(tls, ctx, r)
	if lib.XJS_HasException(tls, ctx) != 0 {
		lib.XFreeValue(tls, ctx, lib.XJS_GetException(tls, ctx))
	}
}
