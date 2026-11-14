package localize

import (
	"io"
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

// Message is a prepared translation and is safe for concurrent use.
type Message struct {
	key   string
	value message
}

// Render executes the template with data, returning the key on failure.
// Arguments follow the same rules as Translator.Translate.
func (m Message) Render(args ...any) string {
	if m.value.tmpl == nil {
		return m.value.text
	}
	var out strings.Builder
	// Use the source size as a hint, capped for large template definitions.
	out.Grow(min(len(m.value.text), 1024))
	if err := m.value.tmpl.Execute(&out, templateData(args)); err != nil {
		return m.key
	}
	return out.String()
}

// WriteTo executes directly into w, returning errors instead of the key.
// Arguments follow the same rules as Translator.Translate.
// On error, w may contain partial output. The caller owns and synchronizes w.
func (m Message) WriteTo(w io.Writer, args ...any) error {
	if m.value.tmpl == nil {
		_, err := io.WriteString(w, m.value.text)
		return err
	}
	return m.value.tmpl.Execute(w, templateData(args))
}

func templateData(args []any) any {
	switch len(args) {
	case 0:
		return nil
	case 1:
		return args[0]
	default:
		return args
	}
}
