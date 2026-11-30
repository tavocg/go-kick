# localize

Go translations selected by `Accept-Language`, with support for `text/template`.

```go
err := localize.AddLanguages(map[string]map[string]string{
	"en": {"hello": "Hello, {{.Name}}!"},
	"es": {"hello": "¡Hola, {{.Name}}!"},
})
if err != nil {
	panic(err)
}
tr := localize.Translator("es-CR,es;q=0.9,en;q=0.8")
tr("hello", struct{ Name string }{"Ana"}) // ¡Hola, Ana!
```

Package-level functions use the global catalog. You can call `AddLanguages`
from multiple `init()` functions or at runtime.

Create a `Localizer` for each independent catalog. Each instance has its own
languages and header length limit.

```go
admin, err := localize.NewLocalizer(map[string]map[string]string{
	"es": {"hello": "Bienvenida al panel, {{.Name}}."},
})
if err != nil {
	panic(err)
}
adminTranslator := admin.Translator("es")
adminTranslator("hello", struct{ Name string }{"Ana"}) // Bienvenida al panel, Ana.
```

You can also start with `var l localize.Localizer` and register languages with
`l.AddLanguages`. You can register each language tag once per instance. A
failed registration leaves the catalog unchanged. Registration, reads, and
header limit updates are safe to perform concurrently.

As in `slog`, `localize.Default()` returns the current global instance. Call
`localize.SetDefault(admin)` to replace it. Package-level functions then use
that instance's languages and settings.

The first language alphabetically is the default. Missing translations fall
back to that language. If the key is still missing, template execution fails,
or the catalog is empty, `tr` returns the key. Each function keeps the selected
and default languages from the time it was created. To use a newly registered
language, call `Translator` or `Writer` again.

Omit arguments for messages that need no data. A single argument, such as a
struct, map, or slice, becomes the template data. Access multiple arguments
with `{{index . 0}}`, `{{index . 1}}`, and so on. Pass a `[]string` as a
single argument and iterate over it with `{{range .}}`.

The default header length limit is 1024 bytes. Headers that exceed the limit
skip parsing and use the default language. Change the global limit with
`localize.SetMaxHeaderBytes(512)` or set an instance's limit with
`l.SetMaxHeaderBytes(512)`. A value of `0` disables the limit. Negative values
return an error.

Use `Writer` to write directly to an `io.Writer`. The returned function
reports write and template errors and may leave partial output.

```go
write := localize.Writer("es")
err := write(w, "hello", struct{ Name string }{"Ana"})
```

Run the example with `go run ./examples/basic`.
