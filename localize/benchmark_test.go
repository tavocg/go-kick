package localize

import (
	"fmt"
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

// Include both language negotiation and the translation that the caller receives.
func BenchmarkRequestTranslation(b *testing.B) {
	l := registered(b, benchmarkBundles())
	mixed := []string{"en-US,en;q=0.9", "es-CR,es;q=0.9,en;q=0.8", "en", "es", "", "fr-CA,fr;q=0.8"}
	varied := make([]string, 512)
	for i := range varied {
		varied[i] = fmt.Sprintf("es-CR,es;q=0.%03d,en;q=0.1", i+100)
	}
	for _, tc := range []struct {
		name    string
		headers []string
	}{
		{"Weighted", mixed[1:2]},
		{"Mixed", mixed},
		{"Varied", varied},
	} {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			i := 0
			for b.Loop() {
				benchmarkString = l.Translator(tc.headers[i])("plain")
				i++
				if i == len(tc.headers) {
					i = 0
				}
			}
		})
	}
}

func BenchmarkParallelNegotiation(b *testing.B) {
	l := registered(b, benchmarkBundles())
	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			if l.Translator("es-CR,es;q=0.9,en;q=0.8")("plain") != "¡Hola!" {
				b.Error("unexpected translation")
			}
		}
	})
}
