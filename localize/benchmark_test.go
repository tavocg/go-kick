package localize

import (
	"strings"
	"testing"
)

func benchmarkBundles() map[string]map[string]string {
	return map[string]map[string]string{
		"en": {"plain": "Hello!", "hello": "Hello, {{.Name}}!", "fallback": "Default", "args": "{{index . 0}}: {{index . 1}}"},
		"es": {"plain": "¡Hola!", "hello": "¡Hola, {{.Name}}!"},
	}
}

func BenchmarkNewLocalizer(b *testing.B) {
	bundles := benchmarkBundles()
	b.ReportAllocs()
	for b.Loop() {
		if _, err := NewLocalizer(bundles); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkNewTranslator(b *testing.B) {
	l, err := NewLocalizer(benchmarkBundles())
	if err != nil {
		b.Fatal(err)
	}
	for _, tc := range []struct{ name, header string }{
		{"empty", ""},
		{"weighted", "es-CR,es;q=0.9,en;q=0.8"},
		{"oversized", strings.Repeat("es,", 1024) + "en"},
	} {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				l.NewTranslator(tc.header)
			}
		})
	}
}

func BenchmarkTranslate(b *testing.B) {
	l, err := NewLocalizer(benchmarkBundles())
	if err != nil {
		b.Fatal(err)
	}
	translate := l.NewTranslator("es-CR,es;q=0.9,en;q=0.8").Translate
	for _, tc := range []struct {
		key  string
		args []any
	}{
		{"plain", nil},
		{"hello", []any{struct{ Name string }{"Ana"}}},
		{"fallback", nil},
		{"missing", nil},
		{"args", []any{"name", "Ana"}},
	} {
		b.Run(tc.key, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				translate(tc.key, tc.args...)
			}
		})
	}
	b.Run("parallel", func(b *testing.B) {
		data := struct{ Name string }{"Ana"}
		b.ReportAllocs()
		b.RunParallel(func(pb *testing.PB) {
			for pb.Next() {
				translate("hello", data)
			}
		})
	})
}
