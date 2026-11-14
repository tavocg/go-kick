package localize

import (
	"strconv"
	"sync"
	"testing"
)

func TestLocalizer(t *testing.T) {
	l, err := NewLocalizer(map[string]map[string]string{
		"en": {"hello": "Hello, {{.Name}}!", "fallback": "Default", "args": "{{index . 0}}: {{index . 1}}"},
		"es": {"hello": "¡Hola, {{.Name}}!"},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		header, key, want string
		data              any
	}{
		{"es-CR, en;q=0.5", "hello", "¡Hola, Ana!", struct{ Name string }{"Ana"}},
		{"es;q=0.2,en;q=0.9", "hello", "Hello, Ana!", struct{ Name string }{"Ana"}},
		{"es", "fallback", "Default", nil},
		{"", "fallback", "Default", nil},
		{"???", "fallback", "Default", nil},
		{"es", "unknown", "unknown", nil},
		{"es", "hello", "hello", struct{ Other string }{}},
		{"en", "args", "name: Ana", []any{"name", "Ana"}},
	} {
		if got := l.NewTranslator(tc.header).Translate(tc.key, tc.data); got != tc.want {
			t.Errorf("header=%q key=%q: got %q, want %q", tc.header, tc.key, got, tc.want)
		}
	}
}

func TestMessageSemantics(t *testing.T) {
	for _, tc := range []struct {
		text, want string
		data       any
	}{
		{"", "", nil},
		{"literal }} and { braces", "literal }} and { braces", nil},
		{"100% café 👋", "100% café 👋", struct{}{}},
		{"a {{- /* comment */ -}} b", "ab", nil},
		{`{{define "inner"}}Hello, {{.Name}}{{end}}{{template "inner" .}}`, "Hello, Ana", struct{ Name string }{"Ana"}},
		{"{{range .}}{{.}}{{end}}", "abc", []string{"a", "b", "c"}},
		{"prefix {{.Missing}}", "key", map[string]string{}},
		{"{{.Name}}", "Ana", &struct{ Name string }{"Ana"}},
	} {
		l, err := NewLocalizer(map[string]map[string]string{"en": {"key": tc.text}})
		if err != nil {
			t.Fatal(err)
		}
		if got := l.NewTranslator("").Translate("key", tc.data); got != tc.want {
			t.Errorf("text=%q: got %q, want %q", tc.text, got, tc.want)
		}
	}
}

func TestConcurrentUseAndInputIsolation(t *testing.T) {
	bundles := map[string]map[string]string{"en": {"hello": "Hello, {{.Name}}!", "plain": "Hello!"}}
	l, err := NewLocalizer(bundles)
	if err != nil {
		t.Fatal(err)
	}
	bundles["en"]["plain"] = "changed"
	delete(bundles, "en")
	translate := l.NewTranslator("").Translate
	var wg sync.WaitGroup
	for i := range 16 {
		name := strconv.Itoa(i)
		wg.Go(func() {
			for range 100 {
				if got := translate("hello", struct{ Name string }{name}); got != "Hello, "+name+"!" {
					t.Errorf("got %q", got)
				}
				if got := l.NewTranslator("en").Translate("plain", nil); got != "Hello!" {
					t.Errorf("input mutation affected translation: %q", got)
				}
			}
		})
	}
	wg.Wait()
}

func TestTranslationResultsRemainIndependent(t *testing.T) {
	l, err := NewLocalizer(map[string]map[string]string{
		"en": {"hello": "Hello, {{.}}!", "broken": "partial {{.Missing}}"},
	})
	if err != nil {
		t.Fatal(err)
	}
	translate := l.NewTranslator("").Translate
	first := translate("hello", "Ana")
	for range 100 {
		if got := translate("broken", struct{}{}); got != "broken" {
			t.Fatalf("failed template returned %q", got)
		}
		if got := translate("hello", "Luis"); got != "Hello, Luis!" {
			t.Fatalf("subsequent translation returned %q", got)
		}
	}
	if first != "Hello, Ana!" {
		t.Fatalf("previous result changed to %q", first)
	}
}

func TestInvalidBundles(t *testing.T) {
	for _, bundles := range []map[string]map[string]string{
		nil,
		{"???": {}},
		{"en": {"broken": "{{"}},
		{"en-us": {}, "en-US": {}},
	} {
		if _, err := NewLocalizer(bundles); err == nil {
			t.Errorf("expected error for %v", bundles)
		}
	}
}
