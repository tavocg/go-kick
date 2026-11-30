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

func BenchmarkAddLanguages(b *testing.B) {
	bundles := benchmarkBundles()
	b.ReportAllocs()
	for b.Loop() {
		var r Localizer
		if err := r.AddLanguages(bundles); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkAddLanguagesSingle(b *testing.B) {
	bundles := map[string]map[string]string{"en": {"plain": "Hello!"}}
	b.ReportAllocs()
	for b.Loop() {
		var r Localizer
		if err := r.AddLanguages(bundles); err != nil {
			b.Fatal(err)
		}
	}
}

var benchmarkTranslateFunc func(string, ...any) string

func BenchmarkTranslator(b *testing.B) {
	l := registered(b, benchmarkBundles())
	b.Cleanup(useDefault(l))
	for _, tc := range []struct{ name, header string }{
		{"empty", ""},
		{"simple", "es"},
		{"weighted", "es-CR,es;q=0.9,en;q=0.8"},
		{"oversized", strings.Repeat("es,", 1024) + "en"},
	} {
		b.Run("global/"+tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				benchmarkTranslateFunc = Translator(tc.header)
			}
		})
		b.Run("instance/"+tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				benchmarkTranslateFunc = l.Translator(tc.header)
			}
		})
	}
}

func BenchmarkAddLanguagesIncremental(b *testing.B) {
	base := registered(b, benchmarkBundles()).current()
	bundles := map[string]map[string]string{"fr": {"plain": "Bonjour !"}}
	b.ReportAllocs()
	for b.Loop() {
		var r Localizer
		r.snapshot.Store(base)
		if err := r.AddLanguages(bundles); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkTranslate(b *testing.B) {
	l := registered(b, benchmarkBundles())
	translate := l.Translator("es-CR,es;q=0.9,en;q=0.8")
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
