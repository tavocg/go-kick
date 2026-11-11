package i18n

func es() map[string]string {
	return map[string]string{
		"hello":    "¡Hola, {{.Name}}!",
		"location": "{{(index . 0).Name}} vive en {{(index . 1).City}}.",
		"names":    "Nombres: {{range $i, $name := .}}{{if $i}}, {{end}}{{$name}}{{end}}.",
	}
}
