package main

import "testing"

func TestShouldHold(t *testing.T) {
	cases := []struct {
		name   string
		acOnly bool
		src    PowerSource
		want   bool
	}{
		{"sempre/tomada", false, PowerAC, true},
		{"sempre/bateria", false, PowerBattery, true},
		{"sempre/desconhecida", false, PowerUnknown, true},
		{"ac-only/tomada", true, PowerAC, true},
		{"ac-only/bateria", true, PowerBattery, false},
		{"ac-only/desconhecida segura (fail open)", true, PowerUnknown, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := (Policy{ACOnly: c.acOnly}).ShouldHold(c.src); got != c.want {
				t.Fatalf("ShouldHold(%v) = %v, want %v", c.src, got, c.want)
			}
		})
	}
}

func TestPowerSourceString(t *testing.T) {
	for src, want := range map[PowerSource]string{
		PowerAC: "tomada", PowerBattery: "bateria", PowerUnknown: "desconhecida",
	} {
		if got := src.String(); got != want {
			t.Errorf("%d.String() = %q, want %q", src, got, want)
		}
	}
}
