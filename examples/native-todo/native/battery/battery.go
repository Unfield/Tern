// Package battery is native-todo's own native module, an example of
// writing one (docs/native.md, "Native modules"): the battery's level and
// whether it charges, and an event when either changes.
//
// The glue only reads the platform: UIDevice's battery monitoring on iOS
// (ios/BatteryModule.swift), the sticky ACTION_BATTERY_CHANGED intent on
// Android (android/BatteryModule.java). Go turns what they report into the
// module's State, the same on both, and decides what is low.
package battery

import (
	"encoding/json"
	"math"

	"github.com/Unfield/Tern/mobile/module"
)

// State is the battery's state, as the app sees it.
type State struct {
	// Level is the charge from 0 to 1; -1 when the phone doesn't say
	// (the iOS Simulator).
	Level float64 `json:"level"`
	// Percent is Level in whole percent (-1 when unknown).
	Percent int `json:"percent"`
	// Charging is true while it charges or is full on the charger.
	Charging bool `json:"charging"`
	// Status is unknown, unplugged, charging or full.
	Status string `json:"status"`
	// Low is true under 20 percent without a charger.
	Low bool `json:"low"`
}

// reading is what the glue reports: the level (0 to 1, or -1) and the
// platform's state.
type reading struct {
	Level  float64 `json:"level"`
	Status string  `json:"status"`
}

// state turns the glue's reading into a State.
func state(r reading) State {
	s := State{Level: r.Level, Percent: -1, Status: r.Status}
	switch r.Status {
	case "charging", "full", "unplugged":
	default:
		s.Status = "unknown"
	}
	if r.Level >= 0 && r.Level <= 1 {
		s.Percent = int(math.Round(r.Level * 100))
	} else {
		s.Level = -1
	}
	s.Charging = s.Status == "charging" || s.Status == "full"
	s.Low = s.Percent >= 0 && s.Percent < 20 && !s.Charging
	return s
}

// Module is the battery module; tern.json lists its package in
// mobile.modules.
var Module = &module.Module{
	Name:    "battery",
	IOS:     module.IOS{Class: "BatteryModule"},
	Android: module.Android{Class: "land.tern.example.BatteryModule"},
	Setup: func(s *module.Setup) {
		// state() asks the glue and returns the State.
		s.Func("state", func(c *module.Ctx) (State, error) {
			var r reading
			if err := c.NativeInto(&r, "read"); err != nil {
				return State{}, err
			}
			return state(r), nil
		})
		// The glue reports changes while the app listens (it hears listen);
		// Go turns each into a State.
		s.Event("change", State{})
		s.Handle("change", func(c *module.Ctx, raw json.RawMessage) {
			var r reading
			if json.Unmarshal(raw, &r) == nil {
				c.Emit("change", state(r))
			}
		})
	},
}
