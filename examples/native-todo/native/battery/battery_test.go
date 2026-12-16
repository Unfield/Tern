package battery

import "testing"

func TestState(t *testing.T) {
	for _, c := range []struct {
		in   reading
		want State
	}{
		{reading{0.5, "charging"}, State{Level: 0.5, Percent: 50, Charging: true, Status: "charging"}},
		{reading{0.15, "unplugged"}, State{Level: 0.15, Percent: 15, Status: "unplugged", Low: true}},
		{reading{1, "full"}, State{Level: 1, Percent: 100, Charging: true, Status: "full"}},
		{reading{-1, "weird"}, State{Level: -1, Percent: -1, Status: "unknown"}},
	} {
		if got := state(c.in); got != c.want {
			t.Errorf("state(%+v) = %+v, want %+v", c.in, got, c.want)
		}
	}
}
