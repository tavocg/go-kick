package localize

import (
	"strconv"
	"strings"
	"sync"
	"testing"
)

func TestLocalizer(t *testing.T) {
	l := registered(t, map[string]map[string]string{
		"en": {"hello": "Hello, {{.Name}}!", "fallback": "Default", "args": "{{index . 0}}: {{index . 1}}"},
		"es": {"hello": "¡Hola, {{.Name}}!"},
	})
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
		if got := l.Translator(tc.header)(tc.key, tc.data); got != tc.want {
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
		l := registered(t, map[string]map[string]string{"en": {"key": tc.text}})
		if got := l.Translator("")("key", tc.data); got != tc.want {
			t.Errorf("text=%q: got %q, want %q", tc.text, got, tc.want)
		}
	}
}

func TestConcurrentUseAndInputIsolation(t *testing.T) {
	bundles := map[string]map[string]string{"en": {"hello": "Hello, {{.Name}}!", "plain": "Hello!"}}
	l := registered(t, bundles)
	bundles["en"]["plain"] = "changed"
	delete(bundles, "en")
	translate := l.Translator("")
	var wg sync.WaitGroup
	for i := range 16 {
		name := strconv.Itoa(i)
		wg.Go(func() {
			for range 100 {
				if got := translate("hello", struct{ Name string }{name}); got != "Hello, "+name+"!" {
					t.Errorf("got %q", got)
				}
				if got := l.Translator("en")("plain", nil); got != "Hello!" {
					t.Errorf("input mutation affected translation: %q", got)
				}
			}
		})
	}
	wg.Wait()
}

func TestTranslationResultsRemainIndependent(t *testing.T) {
	l := registered(t, map[string]map[string]string{
		"en": {"hello": "Hello, {{.}}!", "broken": "partial {{.Missing}}"},
	})
	translate := l.Translator("")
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
	var l Localizer
	if err := l.AddLanguages(nil); err == nil {
		t.Error("AddLanguages accepted an empty registration")
	}

	for _, bundles := range []map[string]map[string]string{
		{"???": {}},
		{"en": {"broken": "{{"}},
		{"en-us": {}, "en-US": {}},
	} {
		l, err := NewLocalizer(bundles)
		if err == nil || l != nil {
			t.Errorf("NewLocalizer(%v) = %v, %v; want nil and an error", bundles, l, err)
		}
	}
}

func registered(t testing.TB, bundles map[string]map[string]string) *Localizer {
	t.Helper()
	l, err := NewLocalizer(bundles)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func TestPackageRegistry(t *testing.T) {
	t.Cleanup(useDefault(registered(t, nil)))

	if got := Translator("es")("hello"); got != "hello" {
		t.Fatalf("empty catalog returned %q", got)
	}
	if err := AddLanguages(map[string]map[string]string{"es": {"hello": "Hola", "fallback": "Anterior"}}); err != nil {
		t.Fatal(err)
	}
	old := Translator("fr")
	if err := AddLanguages(map[string]map[string]string{"en": {"hello": "Hello", "fallback": "Current", "onlyDefault": "Default only"}}); err != nil {
		t.Fatal(err)
	}
	if got := old("fallback"); got != "Anterior" {
		t.Errorf("previous translator returned %q", got)
	}
	if got := Translator("es")("fallback"); got != "Anterior" {
		t.Errorf("selected language returned %q", got)
	}
	if got := Translator("es")("onlyDefault"); got != "Default only" {
		t.Errorf("fallback returned %q", got)
	}
	if got := Translator("fr")("fallback"); got != "Current" {
		t.Errorf("new default returned %q", got)
	}
	if err := SetMaxHeaderBytes(1); err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	if err := Writer("es")(&out, "hello"); err != nil || out.String() != "Hello" {
		t.Errorf("Writer returned %q, %v", out.String(), err)
	}
}

func TestRegistrationIsAtomic(t *testing.T) {
	r := registered(t, map[string]map[string]string{"en-US": {"hello": "Hello"}})
	before := r.current()
	for _, bundles := range []map[string]map[string]string{
		{"es": {"hello": "Hola"}, "en-us": {"hello": "Duplicate"}},
		{"es": {"hello": "Hola"}, "pt": {"hello": "{{"}},
	} {
		if err := r.AddLanguages(bundles); err == nil {
			t.Errorf("accepted invalid batch %v", bundles)
		}
		if r.current() != before {
			t.Fatal("invalid batch changed the catalog")
		}
	}
}

func TestConcurrentRegistrationAndSelection(t *testing.T) {
	r := registered(t, map[string]map[string]string{"en": {"hello": "Hello"}})
	tags := []string{"es", "fr", "it", "pt"}
	var wg sync.WaitGroup
	for _, tag := range tags {
		wg.Go(func() {
			if err := r.AddLanguages(map[string]map[string]string{tag: {"hello": tag}}); err != nil {
				t.Error(err)
			}
		})
		wg.Go(func() {
			for range 100 {
				got := r.Translator(tag)("hello")
				if got != "Hello" && got != tag {
					t.Errorf("header %q returned %q during registration", tag, got)
				}
			}
		})
	}
	wg.Wait()
	for _, tag := range tags {
		if got := r.Translator(tag)("hello"); got != tag {
			t.Errorf("header %q returned %q after registration", tag, got)
		}
	}
}

func useDefault(l *Localizer) func() {
	previous := Default()
	SetDefault(l)
	return func() { SetDefault(previous) }
}

func TestSetDefaultAndIndependentLocalizers(t *testing.T) {
	a := registered(t, map[string]map[string]string{
		"en": {"hello": "Hello from A"},
		"es": {"hello": "Hola desde A"},
	})
	var b Localizer
	t.Cleanup(useDefault(a))
	saved := Translator("es")
	SetDefault(&b)
	if Default() != &b {
		t.Fatal("Default did not return the new localizer")
	}
	if err := AddLanguages(map[string]map[string]string{
		"en": {"hello": "Hello from B", "bOnly": "Only B"},
		"es": {"hello": "Hola desde B"},
	}); err != nil {
		t.Fatal(err)
	}
	if err := SetMaxHeaderBytes(1); err != nil {
		t.Fatal(err)
	}
	if got := b.Translator("es")("hello"); got != "Hello from B" {
		t.Errorf("B returned %q", got)
	}
	if got := a.Translator("es")("hello"); got != "Hola desde A" {
		t.Errorf("A returned %q after changing B's header limit", got)
	}
	if got := a.Translator("")("bOnly"); got != "bOnly" {
		t.Errorf("A picked up B's registration: %q", got)
	}
	if got := saved("hello"); got != "Hola desde A" {
		t.Errorf("saved translator returned %q", got)
	}
}

func TestConcurrentSetDefault(t *testing.T) {
	a := registered(t, map[string]map[string]string{"en": {"hello": "A"}})
	b := registered(t, map[string]map[string]string{"en": {"hello": "B"}})
	t.Cleanup(useDefault(a))

	var wg sync.WaitGroup
	wg.Go(func() {
		for range 500 {
			SetDefault(b)
			SetDefault(a)
		}
	})
	for range 8 {
		wg.Go(func() {
			for range 500 {
				if got := Translator("")("hello"); got != "A" && got != "B" {
					t.Errorf("unexpected translation %q", got)
				}
			}
		})
	}
	wg.Wait()
}

func TestHeaderCacheAfterRegistration(t *testing.T) {
	l := registered(t, map[string]map[string]string{
		"en": {"hello": "Hello"}, "es": {"hello": "Hola"},
	})
	header := "fr-CA,es;q=0.8"
	old := l.Translator(header)
	if got := old("hello"); got != "Hola" {
		t.Fatalf("original match = %q", got)
	}
	if err := l.AddLanguages(map[string]map[string]string{"fr": {"hello": "Salut"}}); err != nil {
		t.Fatal(err)
	}
	if got := l.Translator(header)("hello"); got != "Salut" {
		t.Errorf("updated match = %q", got)
	}
	if got := old("hello"); got != "Hola" {
		t.Errorf("saved match = %q", got)
	}
	if err := l.SetMaxHeaderBytes(4); err != nil {
		t.Fatal(err)
	}
	if got := l.Translator(header)("hello"); got != "Hello" {
		t.Errorf("oversized, previously cached header matched %q", got)
	}
}
