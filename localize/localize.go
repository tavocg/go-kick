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
	matcher        language.Matcher
	translators    []Translator
	maxHeaderBytes int
}

// NewLocalizer parses bundles indexed by language tag, then by message key.
// All messages use text/template syntax. The alphabetically first language is
// the default when the header is empty, invalid, or has no matching language.
func NewLocalizer(bundles map[string]map[string]string, opts ...LocalizerOpt) (*Localizer, error) {
	if len(bundles) == 0 {
		return nil, fmt.Errorf("localize: at least one language is required")
	}
	l := &Localizer{maxHeaderBytes: 1024}
	for _, opt := range opts {
		if opt == nil {
			return nil, fmt.Errorf("localize: nil option")
		}
		if err := opt(l); err != nil {
			return nil, err
		}
	}
	names := slices.Sorted(maps.Keys(bundles))
	tags := make([]language.Tag, len(names))
	l.translators = make([]Translator, len(names))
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
		tags[i] = tag
		l.translators[i] = Translator{selected: messages, fallback: fallback}
	}
	l.matcher = language.NewMatcher(tags)
	return l, nil
}

// NewTranslator selects a reusable translator using an Accept-Language header.
// Headers exceeding the configured byte limit use the default language without
// parsing. The default limit is 1024 bytes; zero disables it.
func (l *Localizer) NewTranslator(header string) *Translator {
	index := 0
	if header != "" && (l.maxHeaderBytes == 0 || len(header) <= l.maxHeaderBytes) {
		_, index = language.MatchStrings(l.matcher, header)
	}
	return &l.translators[index]
}
