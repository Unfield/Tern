package nativeapp

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Unfield/Tern/internal/codegen"
	"github.com/Unfield/Tern/internal/routes"
)

// serverPages lists, by URL pattern, the app's pages that render only with
// the app's server (routes.Route.NeedsServer): they load data, post
// forms or check access there. The router renders the others on the
// device. Endpoints aren't pages and don't count. An app without
// src/routes has none.
func serverPages(appDir string) ([]string, error) {
	if _, err := os.Stat(filepath.Join(appDir, filepath.FromSlash(codegen.RoutesDir))); err != nil {
		return nil, nil //nolint:nilerr // no pages
	}
	m, err := routes.Scan(os.DirFS(appDir), codegen.RoutesDir)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, r := range m.Routes {
		if r.Page != "" && r.NeedsServer() {
			out = append(out, r.Pattern())
		}
	}
	return out, nil
}

// hasPages reports whether the app has src/routes.
func hasPages(appDir string) bool {
	_, err := os.Stat(filepath.Join(appDir, filepath.FromSlash(codegen.RoutesDir)))
	return err == nil
}

// checkServer fails when the app has pages that need its server and
// tern.json has no mobile.server: they would only show an error.
func checkServer(appDir string, c Config) error {
	if c.Server != "" {
		return nil
	}
	pages, err := serverPages(appDir)
	if err != nil || len(pages) == 0 {
		return nil //nolint:nilerr // tern gen reports a broken route tree
	}
	return fmt.Errorf("tern.json has no mobile.server, but %s %s load%s data, post%s forms or check%s access on the app's server: set mobile.server, such as \"https://example.com\", or make %s render on the device (no Load, actions or restricting Access rule in the page's or its layouts' Go; see docs/native/navigation.md)",
		plural(len(pages), "this page", "these pages"), strings.Join(pages, ", "), verbS(len(pages)), verbS(len(pages)), verbS(len(pages)), plural(len(pages), "it", "them"))
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

// verbS is a verb's -s after a subject of n.
func verbS(n int) string {
	if n == 1 {
		return "s"
	}
	return ""
}
