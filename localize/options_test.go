package localize

import (
	"strings"
	"testing"
)

func TestHeaderLimit(t *testing.T) {
	bundles := map[string]map[string]string{"en": {"hello": "Hello"}, "es": {"hello": "Hola"}}
	for _, tc := range []struct {
		name, header, want string
		opts               []LocalizerOpt
	}{
		{"default boundary", "es" + strings.Repeat(" ", 1022), "Hola", nil},
		{"default exceeded", "es" + strings.Repeat(" ", 1023), "Hello", nil},
		{"custom boundary", "es", "Hola", []LocalizerOpt{WithMaxHeaderBytes(2)}},
		{"custom exceeded", "es ", "Hello", []LocalizerOpt{WithMaxHeaderBytes(2)}},
		{"unlimited", "es" + strings.Repeat(" ", 4096), "Hola", []LocalizerOpt{WithMaxHeaderBytes(0)}},
		{"larger limit", "es" + strings.Repeat(" ", 2046), "Hola", []LocalizerOpt{WithMaxHeaderBytes(2048)}},
		{"empty", "", "Hello", []LocalizerOpt{WithMaxHeaderBytes(1)}},
		{"last option wins", "es", "Hola", []LocalizerOpt{WithMaxHeaderBytes(1), WithMaxHeaderBytes(2)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			l, err := NewLocalizer(bundles, tc.opts...)
			if err != nil {
				t.Fatal(err)
			}
			if got := l.NewTranslator(tc.header).Translate("hello"); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
	for _, opts := range [][]LocalizerOpt{{WithMaxHeaderBytes(-1)}, {WithMaxHeaderBytes(-1), WithMaxHeaderBytes(0)}, {nil}} {
		if l, err := NewLocalizer(bundles, opts...); err == nil || l != nil {
			t.Errorf("expected invalid option to return nil and an error, got %v, %v", l, err)
		}
	}
}
