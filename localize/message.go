package localize

import (
	"strings"
	"text/template"
)

type message struct {
	text string
	tmpl *template.Template
}

func parseMessage(key, text string) (message, error) {
	m := message{text: text}
	var err error
	if strings.Contains(text, "{{") {
		m.tmpl, err = template.New(key).Option("missingkey=error").Parse(text)
	}
	return m, err
}

func (m message) render(key string, args []any) string {
	if m.tmpl == nil {
		return m.text
	}
	var data any
	if len(args) == 1 {
		data = args[0]
	} else if len(args) > 1 {
		data = args
	}
	var out strings.Builder
	// Use the source size as a hint, capped for large template definitions.
	out.Grow(min(len(m.text), 1024))
	if err := m.tmpl.Execute(&out, data); err != nil {
		return key
	}
	return out.String()
}
