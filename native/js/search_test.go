package js

import "testing"

func TestSearchObject(t *testing.T) {
	objs := make([]*Object, 11)
	a := make([]Value, 0, 22)
	for i := range objs {
		objs[i] = &Object{}
		a = append(a, objs[i], float64(i))
	}
	for i, o := range objs {
		if got := search(a, 0, o); got != 2*i {
			t.Errorf("search(obj %d) = %d, want %d", i, got, 2*i)
		}
		if got := search(a, 2*i+1, o); got != -1 {
			t.Errorf("search(obj %d) from %d = %d, want -1", i, 2*i+1, got)
		}
	}
	if got := search(a, 0, &Object{}); got != -1 {
		t.Errorf("search(other object) = %d, want -1", got)
	}
	if got := search(a, 100, objs[0]); got != -1 {
		t.Errorf("search from past the end = %d, want -1", got)
	}
}

func BenchmarkSearchObject1000(b *testing.B) {
	a := make([]Value, 1000)
	for i := range a {
		a[i] = &Object{}
	}
	x := a[999]
	for b.Loop() {
		if search(a, 0, x) != 999 {
			b.Fatal("not found")
		}
	}
}
