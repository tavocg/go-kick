// Package localize provides translations selected by an Accept-Language header.
package localize

import (
	"fmt"
	"maps"
	"slices"

	"golang.org/x/text/language"
)

// Localizer stores parsed translations and is safe for concurrent use.
type Localizer struct {
	matcher    language.Matcher
	localizers []func(string, ...any) string
}

// NewLocalizer parses bundles indexed by language tag, then by message key.
// All messages use text/template syntax. The alphabetically first language is
// the default when the header is empty, invalid, or has no matching language.
func NewLocalizer(bundles map[string]map[string]string) (*Localizer, error) {
	if len(bundles) == 0 {
		return nil, fmt.Errorf("localize: at least one language is required")
	}
	names := slices.Sorted(maps.Keys(bundles))
	tags := make([]language.Tag, len(names))
	l := &Localizer{localizers: make([]func(string, ...any) string, len(names))}
	var fallback map[string]message
	seen := make(map[language.Tag]bool)
	for i, name := range names {
		tag, err := language.Parse(name)
		if err != nil {
			return nil, fmt.Errorf("localize: language %q: %w", name, err)
		}
		if seen[tag] {
			return nil, fmt.Errorf("localize: duplicate language %q", name)
		}
		seen[tag] = true
		messages := make(map[string]message, len(bundles[name]))
		for key, text := range bundles[name] {
			m, err := parseMessage(key, text)
			if err != nil {
				return nil, fmt.Errorf("localize: language %q, key %q: %w", name, key, err)
			}
			messages[key] = m
		}
		if i == 0 {
			fallback = messages
		}
		tags[i], l.localizers[i] = tag, localizerFunc(messages, fallback)
	}
	l.matcher = language.NewMatcher(tags)
	return l, nil
}

// LocalizerFunc selects translations using an Accept-Language header.
// One argument becomes the template data; multiple arguments become []any and
// can be accessed using {{index . 0}}. Missing translations fall back to the
// default language. Missing keys and template execution errors return the key.
func (l *Localizer) LocalizerFunc(header string) func(string, ...any) string {
	index := 0
	if header != "" {
		_, index = language.MatchStrings(l.matcher, header)
	}
	return l.localizers[index]
}

func localizerFunc(selected, fallback map[string]message) func(string, ...any) string {
	return func(key string, args ...any) string {
		m, ok := selected[key]
		if !ok {
			m, ok = fallback[key]
		}
		if !ok {
			return key
		}
		return m.render(key, args)
	}
}
