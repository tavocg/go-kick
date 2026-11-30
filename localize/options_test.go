package localize

import (
	"strings"
	"testing"
)

func TestHeaderLimit(t *testing.T) {
	bundles := map[string]map[string]string{"en": {"hello": "Hello"}, "es": {"hello": "Hola"}}
	for _, tc := range []struct {
		name, header, want string
		limits             []int
	}{
		{"default boundary", "es" + strings.Repeat(" ", 1022), "Hola", nil},
		{"default exceeded", "es" + strings.Repeat(" ", 1023), "Hello", nil},
		{"custom boundary", "es", "Hola", []int{2}},
		{"custom exceeded", "es ", "Hello", []int{2}},
		{"unlimited", "es" + strings.Repeat(" ", 4096), "Hola", []int{0}},
		{"larger limit", "es" + strings.Repeat(" ", 2046), "Hola", []int{2048}},
		{"empty", "", "Hello", []int{1}},
		{"last option wins", "es", "Hola", []int{1, 2}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			l := registered(t, bundles)
			for _, limit := range tc.limits {
				if err := l.SetMaxHeaderBytes(limit); err != nil {
					t.Fatal(err)
				}
			}
			if got := l.Translator(tc.header)("hello"); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
	l := registered(t, bundles)
	if err := l.SetMaxHeaderBytes(-1); err == nil {
		t.Fatal("expected an error for negative limit")
	}
	if got := l.Translator("es")("hello"); got != "Hola" {
		t.Errorf("invalid limit changed translation to %q", got)
	}
}
