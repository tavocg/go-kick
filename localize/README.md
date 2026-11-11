# localize

Traducciones en Go según `Accept-Language`, con soporte para `text/template`.

```go
l, err := localize.NewLocalizer(map[string]map[string]string{
	"en": {"hello": "Hello, {{.Name}}!"},
	"es": {"hello": "¡Hola, {{.Name}}!"},
})
if err != nil {
	panic(err)
}
translate := l.LocalizerFunc("es-CR,es;q=0.9,en;q=0.8")
translate("hello", struct{ Name string }{"Ana"}) // ¡Hola, Ana!
```

Ejemplo con módulo aparte: `go run ./examples/basic`.
