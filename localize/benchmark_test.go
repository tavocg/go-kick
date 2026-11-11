package localize

import "testing"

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

func BenchmarkLocalizerFunc(b *testing.B) {
	l, err := NewLocalizer(benchmarkBundles())
	if err != nil {
		b.Fatal(err)
	}
	for _, header := range []string{"", "es-CR,es;q=0.9,en;q=0.8"} {
		b.Run(header, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				l.LocalizerFunc(header)
			}
		})
	}
}

func BenchmarkTranslate(b *testing.B) {
	l, err := NewLocalizer(benchmarkBundles())
	if err != nil {
		b.Fatal(err)
	}
	translate := l.LocalizerFunc("es-CR,es;q=0.9,en;q=0.8")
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
