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
tr := l.NewTranslator("es-CR,es;q=0.9,en;q=0.8")
tr.Translate("hello", struct{ Name string }{"Ana"}) // ¡Hola, Ana!
```

Crea el localizador una vez al iniciar. Puedes omitir los argumentos para texto
sin datos. Un único argumento (struct, mapa o slice) se pasa directamente a la
plantilla; varios argumentos se acceden con `{{index . 0}}`, `{{index . 1}}`, etc.
Un `[]string` se pasa sin `...` y puede recorrerse con `{{range .}}`.

Los headers mayores de 1024 bytes usan el idioma predeterminado sin parsearse.
Configura el límite con `localize.NewLocalizer(bundles, localize.WithMaxHeaderBytes(512))`.
El valor `0` desactiva el límite; los negativos devuelven un error.

Para repetir una clave o escribir directamente a un destino:

```go
tr := l.NewTranslator("es")
msg := tr.Message("hello")
msg.Render(struct{ Name string }{"Ana"})
err = tr.WriteTo(w, "hello", struct{ Name string }{"Ana"}) // w es io.Writer
```

Las traducciones faltantes usan el primer idioma alfabéticamente y luego la key.
Los métodos que devuelven string retornan la key si falla la plantilla.
`WriteTo` devuelve el error y puede dejar salida parcial; reutiliza un buffer
propio si necesitas comprobar el resultado antes de escribirlo al destino final.

Ejemplo con módulo aparte: `go run ./examples/basic`.
