package localize

import (
	"io"
	"strings"
)

// Translator holds a selected language and is safe for concurrent use.
type Translator struct {
	selected, fallback map[string]message
}

// Translate renders a message, returning its key if execution fails.
// A single argument is the template data; multiple arguments become []any,
// accessible with {{index . 0}}. With no arguments, the data is nil.
func (t *Translator) Translate(key string, args ...any) string {
	m := t.lookup(key)
	if m.tmpl == nil {
		return m.text
	}
	var out strings.Builder
	out.Grow(min(len(m.text), 1024))
	if err := m.tmpl.Execute(&out, templateData(args)); err != nil {
		return key
	}
	return out.String()
}

func (t *Translator) lookup(key string) message {
	m, ok := t.selected[key]
	if !ok {
		m, ok = t.fallback[key]
	}
	if !ok {
		m = message{text: key}
	}
	return m
}

// WriteTo renders directly to w. Errors are returned and may leave partial output.
// Arguments follow the same rules as Translate.
// Concurrent calls must use independent writers or synchronize access to w.
func (t *Translator) WriteTo(w io.Writer, key string, args ...any) error {
	m := t.lookup(key)
	if m.tmpl == nil {
		_, err := io.WriteString(w, m.text)
		return err
	}
	return m.tmpl.Execute(w, templateData(args))
}
