package localize

import (
	"io"
	"strings"
)

type messages struct {
	selected, fallback map[string]message
}

func (t messages) translate(key string, args ...any) string {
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

func (t messages) lookup(key string) message {
	m, ok := t.selected[key]
	if !ok {
		m, ok = t.fallback[key]
	}
	if !ok {
		m = message{text: key}
	}
	return m
}

func (t messages) writeTo(w io.Writer, key string, args ...any) error {
	m := t.lookup(key)
	if m.tmpl == nil {
		_, err := io.WriteString(w, m.text)
		return err
	}
	return m.tmpl.Execute(w, templateData(args))
}
