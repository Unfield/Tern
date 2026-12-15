// Package mobile is the Go side of Tern Native: it runs a Svelte app,
// compiled from JavaScript to Go, as native views. It is experimental:
// nothing in kit depends on it and its API changes without notice.
//
// The app's components are ordinary Svelte (HTML elements and a subset of
// CSS). @ternkit/tern/native builds them for a custom renderer that
// records every change as an operation; Tern's JS→Go compiler turns that
// bundle into a Go package. An App runs the bundle, mirrors the element
// tree it builds, lays it out with CSS (internal/layout, the layouter
// package pdf uses) and describes the result to a host, such as the
// Swift host in mobile/ios, as a tree of views. After each event it sends
// only what changed: patches.
//
//	Svelte (Go)  --ops-->  element tree  --layout-->  frames  --diff-->  patches (JSON)  -->  host
//	host  --events (click, input, change, keydown, scroll)-->  App
//
// Layout is incremental: an element whose attributes, text or children
// changed is laid out again with its ancestors, and everything else is
// reused or moved. Views are nested as the elements are, and an element
// with overflow: auto or scroll becomes a scroll view. Inside scroll
// views only what is on screen, plus a margin, gets views: a list of
// thousands of rows has views for a few dozen.
//
// An App is not safe for concurrent use: the host calls it from one
// thread (the main thread on iOS).
package mobile
