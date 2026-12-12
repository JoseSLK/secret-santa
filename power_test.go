package main

import (
	"strings"
	"testing"
)

func TestPowerLabel(t *testing.T) {
	if got := powerLabel("cafe"); got != "Funciona solo con café y aguinaldo" {
		t.Fatalf("catalog key: got %q", got)
	}
	if got := powerLabel("Encuentra el regalo perfecto en 5 minutos"); got != "Encuentra el regalo perfecto en 5 minutos" {
		t.Fatalf("custom text: got %q", got)
	}
}

func TestChoosePower(t *testing.T) {
	const mine = "Envuelve con los ojos cerrados"
	cases := []struct {
		name, selected, custom, current, want string
		ok                                    bool
	}{
		{"preset", "siesta", "", "cafe", "siesta", true},
		{"custom radio", "custom", "  Vuela en trineo  ", "cafe", "Vuela en trineo", true},
		{"custom radio empty keeps current", "custom", "   ", "cafe", "cafe", true},
		{"typed without picking the radio (no JS)", "cafe", "Vuela en trineo", "cafe", "Vuela en trineo", true},
		{"preset over unchanged custom text", "siesta", mine, mine, "siesta", true},
		{"unchanged custom", "custom", mine, mine, mine, true},
		{"unknown key keeps current", "hack", "", "cafe", "cafe", true},
		{"too long", "custom", strings.Repeat("ñ", 81), "cafe", "", false},
	}
	for _, c := range cases {
		got, ok := choosePower(c.selected, c.custom, c.current)
		if got != c.want || ok != c.ok {
			t.Errorf("%s: got (%q, %v), want (%q, %v)", c.name, got, ok, c.want, c.ok)
		}
	}
}
