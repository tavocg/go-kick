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
