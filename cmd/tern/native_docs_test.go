package main

import (
	"bytes"
	"os"
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"
)

// TestNativeCLIDocs: docs/native/cli.md lists every tern native command
// that tern native -h lists, and for each command exactly the flags its -h
// prints, less deprecated ones. Tern Native's CLI is part of its stable
// API (docs/native/api.md), so a flag added, renamed or removed without
// the reference changing fails here.
func TestNativeCLIDocs(t *testing.T) {
	doc, err := os.ReadFile("../../docs/native/cli.md")
	if err != nil {
		t.Fatal(err)
	}
	text := string(doc)

	// The commands: tern native -h's list against the reference's table.
	var help bytes.Buffer
	if code := run([]string{"native", "-h"}, &help, &help); code != 0 {
		t.Fatalf("tern native -h: exit %d", code)
	}
	cmdRe := regexp.MustCompile(`(?m)^  ([a-z]+) +\S`)
	var cmds []string
	for _, m := range cmdRe.FindAllStringSubmatch(help.String(), -1) {
		cmds = append(cmds, m[1])
	}
	docCmdRe := regexp.MustCompile("(?m)^\\| \\[`([a-z]+)`\\]\\(#tern-native-[a-z]+\\) \\|")
	var docCmds []string
	for _, m := range docCmdRe.FindAllStringSubmatch(text, -1) {
		docCmds = append(docCmds, m[1])
	}
	sort.Strings(cmds)
	sort.Strings(docCmds)
	if len(cmds) == 0 || !slices.Equal(cmds, docCmds) {
		t.Errorf("commands: tern native -h has %v, cli.md %v", cmds, docCmds)
	}

	flagRe := regexp.MustCompile(`^  -([a-z0-9-]+)(?:\t(.*)| [^\t]*)?$`)
	docFlagRe := regexp.MustCompile("(?m)^\\| `-([a-z0-9-]+)")
	for _, cmd := range cmds {
		var out bytes.Buffer
		run([]string{"native", cmd, "-h"}, &out, &out)
		// flag's usage: "  -name type" and the usage on the next line, or
		// "  -v\tusage" for a one-letter flag.
		var flags []string
		lines := strings.Split(out.String(), "\n")
		for i, l := range lines {
			m := flagRe.FindStringSubmatch(l)
			if m == nil {
				continue
			}
			usage := strings.TrimSpace(m[2])
			if usage == "" && i+1 < len(lines) {
				usage = strings.TrimSpace(lines[i+1])
			}
			if !strings.HasPrefix(usage, "deprecated") {
				flags = append(flags, m[1])
			}
		}
		// The command's section: from its heading to the next.
		_, sec, ok := strings.Cut(text, "\n## tern native "+cmd+"\n")
		if !ok {
			t.Errorf("cli.md has no section ## tern native %s", cmd)
			continue
		}
		if i := strings.Index(sec, "\n## "); i >= 0 {
			sec = sec[:i]
		}
		var docFlags []string
		for _, m := range docFlagRe.FindAllStringSubmatch(sec, -1) {
			docFlags = append(docFlags, m[1])
		}
		sort.Strings(flags)
		sort.Strings(docFlags)
		// A flag may also name a row of the output table (-android).
		docFlags = slices.Compact(docFlags)
		if !slices.Equal(flags, docFlags) {
			t.Errorf("tern native %s: -h has %v, cli.md %v", cmd, flags, docFlags)
		}
	}
}
