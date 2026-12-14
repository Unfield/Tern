// Command customrenderer drives a Svelte component, compiled for a custom
// renderer (src/tree.js), from Go: once in QuickJS, as Tern's fallback
// renderer would, and once compiled to Go by Tern's native compiler
// (internal/native), with no JavaScript engine.
//
//	./gen.sh   # bundles, Node's output (dist/want.txt), native/app, native/ssr
//	go run .
//
// It also renders the component through Svelte's server output, compiled
// the same way (native/ssr), as Tern renders pages today, to compare a
// server render with mounting through the renderer.
package main

import (
	_ "embed"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/Unfield/Tern/native/js"
	"modernc.org/quickjs"

	app "customrenderer/native/app"
	ssr "customrenderer/native/ssr"
)

//go:embed dist/app/app.js
var bundle string

const props = `{"title":"Heute","tasks":[{"id":1,"title":"Release v1.30","done":false},{"id":2,"title":"ADR schreiben","done":true},{"id":3,"title":"Spike","done":false}]}`

// host is what both engines offer: call app.<name>(args...) and get a string.
type host interface {
	call(name string, args ...string) string
}

type nativeHost struct {
	rt  *js.Realm
	app js.Value
}

func (h nativeHost) call(name string, args ...string) string {
	f := h.app.(*js.Object).Get(name)
	vals := make([]js.Value, len(args))
	for i, a := range args {
		vals[i] = a
	}
	out := js.ToString(js.Call(f, h.app, vals...))
	h.rt.RunJobs()
	return out
}

type quickHost struct{ vm *quickjs.VM }

func (h quickHost) call(name string, args ...string) string {
	quoted := make([]string, len(args))
	for i, a := range args {
		quoted[i] = fmt.Sprintf("%q", a)
	}
	v, err := h.vm.Eval(fmt.Sprintf("String(app.%s(%s))", name, strings.Join(quoted, ",")), quickjs.EvalGlobal)
	if err != nil {
		panic(fmt.Sprintf("app.%s: %v", name, err))
	}
	return fmt.Sprint(v)
}

func run(label string, start func() host) {
	t := time.Now()
	h := start()
	boot := time.Since(t)
	t = time.Now()
	h.call("mount", props)
	mount := time.Since(t)
	clicks := []string{"t1", "filter", "t3", "add", "filter", "clear"}
	for _, id := range clicks {
		h.call("click", id)
	}
	final := h.call("text")
	nativeTree := h.call("native")
	same := "differs from Node"
	if want, err := os.ReadFile("dist/want.txt"); err == nil && string(want) == final+"\n"+nativeTree {
		same = "same as Node"
	}
	h.call("unmount")
	h.call("mount", props)
	const n = 2000
	t = time.Now()
	for i := 0; i < n; i++ {
		h.call("click", "t1")
	}
	click := time.Since(t) / n
	fmt.Printf("== %s\nstart %v, mount %v, click (warm) %v\n%s\nnative view tree: %d bytes; text and tree %s\n%s\n\n", label, boot.Round(time.Microsecond), mount.Round(time.Microsecond), click.Round(100*time.Nanosecond), final, len(nativeTree), same, h.call("stats"))
	if os.Getenv("SHOW_TREE") != "" {
		fmt.Println(nativeTree)
	}
}

// serverRender compares a server render (Svelte's server output) with a
// mount through the renderer on a fresh tree, both compiled to Go.
func serverRender() {
	const n = 2000
	rt := ssr.New(nil)
	rt.RunJobs()
	f := rt.Global.Get("ssr")
	html := js.ToString(js.Call(f, js.Undefined, props))
	t := time.Now()
	for i := 0; i < n; i++ {
		js.Call(f, js.Undefined, props)
	}
	perSSR := time.Since(t) / n
	h := nativeHost{rt: app.New(nil)}
	h.rt.RunJobs()
	h.app = h.rt.Global.Get("app")
	h.call("render", props)
	t = time.Now()
	for i := 0; i < n; i++ {
		h.call("render", props)
	}
	perMount := time.Since(t) / n
	fmt.Printf("== Server render, both compiled to Go\nsvelte/server render: %v per page (%d bytes of HTML)\nmount through the renderer + read + unmount: %v per page\n\n%s\n", perSSR.Round(100*time.Nanosecond), len(html), perMount.Round(100*time.Nanosecond), html)
}

func main() {
	defer serverRender()
	run("Tern native (JS compiled to Go, no engine)", func() host {
		rt := app.New(nil)
		rt.RunJobs()
		return nativeHost{rt: rt, app: rt.Global.Get("app")}
	})
	run("QuickJS (modernc.org/quickjs)", func() host {
		vm, err := quickjs.NewVM()
		if err != nil {
			panic(err)
		}
		if _, err := vm.Eval(bundle, quickjs.EvalGlobal); err != nil {
			panic(err)
		}
		return quickHost{vm: vm}
	})
}
