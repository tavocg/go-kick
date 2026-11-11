package i18n

func en() map[string]string {
	return map[string]string{
		"hello":    "Hello, {{.Name}}!",
		"location": "{{(index . 0).Name}} lives in {{(index . 1).City}}.",
		"names":    "Names: {{range $i, $name := .}}{{if $i}}, {{end}}{{$name}}{{end}}.",
	}
}
