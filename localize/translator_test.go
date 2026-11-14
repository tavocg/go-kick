package localize

import (
	"bytes"
	"errors"
	"io"
	"strconv"
	"sync"
	"testing"
)

func TestVariadicArguments(t *testing.T) {
	person := struct{ Name string }{"Ana"}
	place := struct{ City string }{"San José"}
	for _, tc := range []struct {
		name, text, want string
		args             []any
	}{
		{"plain", "Hello", "Hello", nil},
		{"no data", "{{if .}}data{{else}}none{{end}}", "none", nil},
		{"explicit nil", "{{if .}}data{{else}}none{{end}}", "none", []any{nil}},
		{"one struct", "{{.Name}}", "Ana", []any{person}},
		{"two structs", "{{(index . 0).Name}}: {{(index . 1).City}}", "Ana: San José", []any{person, place}},
		{"two pointers", "{{(index . 0).Name}}: {{(index . 1).City}}", "Ana: San José", []any{&person, &place}},
		{"string slice", "{{range .}}[{{.}}]{{end}}", "[Ana][Luis]", []any{[]string{"Ana", "Luis"}}},
		{"nil slice", "{{range .}}{{.}}{{else}}empty{{end}}", "empty", []any{[]string(nil)}},
		{"any slice", "{{index . 0}}: {{index . 1}}", "Ana: Luis", []any{[]any{"Ana", "Luis"}}},
		{"separate strings", "{{index . 0}}: {{index . 1}}", "Ana: Luis", []any{"Ana", "Luis"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			l, err := NewLocalizer(map[string]map[string]string{"en": {"key": tc.text}})
			if err != nil {
				t.Fatal(err)
			}
			tr := l.NewTranslator("")
			m := tr.Message("key")
			for name, render := range map[string]func(...any) string{
				"Translate": func(args ...any) string { return tr.Translate("key", args...) },
				"Render":    m.Render,
			} {
				if got := render(tc.args...); got != tc.want {
					t.Errorf("%s = %q; want %q", name, got, tc.want)
				}
			}
			for name, write := range map[string]func(io.Writer, ...any) error{
				"Translator.WriteTo": func(w io.Writer, args ...any) error { return tr.WriteTo(w, "key", args...) },
				"Message.WriteTo":    m.WriteTo,
			} {
				var out bytes.Buffer
				if err := write(&out, tc.args...); err != nil || out.String() != tc.want {
					t.Errorf("%s = %q, %v; want %q", name, out.String(), err, tc.want)
				}
			}
		})
	}
}

func TestTranslatorAPIs(t *testing.T) {
	l, err := NewLocalizer(map[string]map[string]string{
		"en": {"hello": "Hello, {{.Name}}!", "plain": "Default", "empty": "", "broken": "prefix {{.Missing}}"},
		"es": {"hello": "¡Hola, {{.Name}}!"},
	})
	if err != nil {
		t.Fatal(err)
	}
	tr := l.NewTranslator("es-CR,en;q=0.5")
	data := struct{ Name string }{"Ana"}
	for key, want := range map[string]string{"hello": "¡Hola, Ana!", "plain": "Default", "empty": "", "missing": "missing"} {
		m := tr.Message(key)
		if got := tr.Translate(key, data); got != want {
			t.Errorf("Translate(%q) = %q; want %q", key, got, want)
		}
		if got := m.Render(data); got != want {
			t.Errorf("Render(%q) = %q; want %q", key, got, want)
		}
		var out bytes.Buffer
		if err := tr.WriteTo(&out, key, data); err != nil || out.String() != want {
			t.Errorf("WriteTo(%q) = %q, %v; want %q", key, out.String(), err, want)
		}
		out.Reset()
		if err := m.WriteTo(&out, data); err != nil || out.String() != want {
			t.Errorf("Message.WriteTo(%q) = %q, %v; want %q", key, out.String(), err, want)
		}
	}
	var out bytes.Buffer
	if err := tr.WriteTo(&out, "broken", data); err == nil || out.String() != "prefix " {
		t.Fatalf("expected template error and partial output; got %q, %v", out.String(), err)
	}
	if got := tr.Message("broken").Render(data); got != "broken" {
		t.Fatalf("expected key on render error, got %q", got)
	}
	wantErr := errors.New("write failed")
	for _, key := range []string{"hello", "plain", "missing"} {
		if err := tr.WriteTo(failingWriter{wantErr}, key, data); !errors.Is(err, wantErr) {
			t.Errorf("WriteTo(%q) lost writer error: %v", key, err)
		}
	}
}

type failingWriter struct{ err error }

func (w failingWriter) Write([]byte) (int, error) { return 0, w.err }

func TestPreparedMessageConcurrentUse(t *testing.T) {
	l, err := NewLocalizer(map[string]map[string]string{
		"en": {"hello": "Hello, {{.Name}}!"},
		"es": {"hello": "¡Hola, {{.Name}}!"},
	})
	if err != nil {
		t.Fatal(err)
	}
	en, es := l.NewTranslator("en").Message("hello"), l.NewTranslator("es").Message("hello")
	var wg sync.WaitGroup
	for i := range 16 {
		wg.Go(func() {
			data := struct{ Name string }{strconv.Itoa(i)}
			var out bytes.Buffer
			for range 100 {
				if got := en.Render(data); got != "Hello, "+data.Name+"!" {
					t.Errorf("unexpected English result: %q", got)
				}
				out.Reset()
				if err := es.WriteTo(&out, data); err != nil || out.String() != "¡Hola, "+data.Name+"!" {
					t.Errorf("unexpected Spanish result: %q, %v", out.String(), err)
				}
			}
		})
	}
	wg.Wait()
}
