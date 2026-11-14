package localize

import "io"

// Translator holds a selected language and is safe for concurrent use.
type Translator struct {
	selected, fallback map[string]message
}

// Translate renders a message, returning its key if execution fails.
// A single argument is the template data; multiple arguments become []any,
// accessible with {{index . 0}}. With no arguments, the data is nil.
func (t *Translator) Translate(key string, args ...any) string {
	return t.Message(key).Render(args...)
}

// Message prepares a key for repeated rendering without further map lookups.
// Missing translations fall back to the default language, then to the key.
func (t *Translator) Message(key string) Message {
	m, ok := t.selected[key]
	if !ok {
		m, ok = t.fallback[key]
	}
	if !ok {
		m = message{text: key}
	}
	return Message{key: key, value: m}
}

// WriteTo renders directly to w. Errors are returned and may leave partial output.
// Arguments follow the same rules as Translate.
// Concurrent calls must use independent writers or synchronize access to w.
func (t *Translator) WriteTo(w io.Writer, key string, args ...any) error {
	return t.Message(key).WriteTo(w, args...)
}
