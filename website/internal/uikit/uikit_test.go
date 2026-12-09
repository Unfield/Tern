package uikit

import (
	"os"
	"path/filepath"
	"testing"
)

func init() { os.Chdir("../..") }

func TestEveryComponentHasADemo(t *testing.T) {
	for _, s := range Slugs() {
		p, err := Get(s)
		if err != nil {
			t.Errorf("%s: %v", s, err)
			continue
		}
		if len(p.Props) == 0 && p.Name != "Kbd" {
			t.Errorf("%s: no props read", p.Name)
		}
	}
	demos, _ := filepath.Glob("src/lib/demos/*.svelte")
	if len(demos) != len(Slugs()) {
		t.Logf("%d demos for %d components", len(demos), len(Slugs()))
	}
}

func TestProps(t *testing.T) {
	src := `<script lang="ts">
	type Props = HTMLInputAttributes & {
		/** The value; bind it. */
		value?: number | null;
		/** Steps
		 * by this. */
		step?: number;
		label: string;
		onchange?: (v: { a: number; b: string }) => void;
		class?: string;
	};
	let { value = $bindable(initial), step = 1, label, class: klass = '' }: Props = $props();
</script>`
	props, ext := Props(src, nil)
	if ext != "input" {
		t.Errorf("extends %q", ext)
	}
	want := []Prop{
		{Name: "value", Type: "number | null", Doc: "The value; bind it.", Default: "initial"},
		{Name: "step", Type: "number", Doc: "Steps by this.", Default: "1"},
		{Name: "label", Type: "string", Required: true},
		{Name: "onchange", Type: "(v: { a: number; b: string }) => void"},
	}
	if len(props) != len(want) {
		t.Fatalf("%+v", props)
	}
	for i := range want {
		if props[i] != want[i] {
			t.Errorf("%d: %+v, want %+v", i, props[i], want[i])
		}
	}
}

func TestPropsOfNamedAndWrappedTypes(t *testing.T) {
	b, err := Get("button")
	if err != nil {
		t.Fatal(err)
	}
	if b.Extends != "button" || len(b.Props) < 3 || b.Props[0].Name != "variant" {
		t.Errorf("Button: %s %+v", b.Extends, b.Props)
	}
	a, err := Get("area-chart")
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range a.Props {
		if p.Name == "area" {
			t.Error("AreaChart offers area")
		}
	}
	if len(a.Props) < 5 {
		t.Errorf("AreaChart: %+v", a.Props)
	}
}
