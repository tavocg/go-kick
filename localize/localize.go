// Package localize provides translations selected by an Accept-Language header.
package localize

import (
	"fmt"
	"io"
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	"golang.org/x/text/language"
)

// Localizer holds a catalog of translations and is safe for concurrent use.
// Its zero value is an empty catalog. A Localizer must not be copied after
// first use.
type Localizer struct {
	mu       sync.Mutex
	snapshot atomic.Pointer[catalog]
}

type catalog struct {
	matcher        *cachedMatcher
	languages      []bundle
	maxHeaderBytes int
}

type bundle struct {
	name     string
	tag      language.Tag
	messages map[string]message
	translation
}

type translation struct {
	translate func(string, ...any) string
	writeTo   func(io.Writer, string, ...any) error
}

var (
	defaultLocalizer atomic.Pointer[Localizer]
	emptyCatalog     = catalog{maxHeaderBytes: 1024}
	emptyMessages    messages
	emptyTranslation = translation{
		translate: emptyMessages.translate,
		writeTo:   emptyMessages.writeTo,
	}
)

func init() {
	defaultLocalizer.Store(new(Localizer))
}

// Default returns the Localizer used by the package-level functions.
func Default() *Localizer {
	return defaultLocalizer.Load()
}

// SetDefault replaces the Localizer used by the package-level functions.
// It is safe to call concurrently and panics if l is nil.
func SetDefault(l *Localizer) {
	if l == nil {
		panic("localize: nil default Localizer")
	}
	defaultLocalizer.Store(l)
}

// NewLocalizer creates a Localizer with the supplied bundles. Pass nil or an
// empty map to create an empty catalog.
func NewLocalizer(bundles map[string]map[string]string) (*Localizer, error) {
	l := new(Localizer)
	if len(bundles) != 0 {
		if err := l.AddLanguages(bundles); err != nil {
			return nil, err
		}
	}
	return l, nil
}

// AddLanguages registers bundles with the [Default] Localizer.
func AddLanguages(bundles map[string]map[string]string) error {
	return Default().AddLanguages(bundles)
}

// AddLanguages registers bundles indexed by language tag, then by message key.
// Each language can be registered once. A failed call leaves all languages
// unchanged. Messages use text/template syntax. The alphabetically first
// registered language is the default.
func (l *Localizer) AddLanguages(bundles map[string]map[string]string) error {
	if len(bundles) == 0 {
		return fmt.Errorf("localize: at least one language is required")
	}

	added := make([]bundle, 0, len(bundles))
	for name, texts := range bundles {
		tag, err := language.Parse(name)
		if err != nil {
			return fmt.Errorf("localize: language %q: %w", name, err)
		}
		parsed := make(map[string]message, len(texts))
		for key, text := range texts {
			m, err := parseMessage(key, text)
			if err != nil {
				return fmt.Errorf("localize: language %q, key %q: %w", name, key, err)
			}
			parsed[key] = m
		}
		added = append(added, bundle{name: name, tag: tag, messages: parsed})
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	current := l.current()
	languages := added
	if len(current.languages) != 0 {
		languages = make([]bundle, 0, len(current.languages)+len(added))
		languages = append(languages, current.languages...)
		languages = append(languages, added...)
	}
	slices.SortFunc(languages, func(a, b bundle) int { return strings.Compare(a.name, b.name) })

	tags := make([]language.Tag, len(languages))
	seen := make(map[language.Tag]struct{}, len(languages))
	for i, entry := range languages {
		if _, ok := seen[entry.tag]; ok {
			return fmt.Errorf("localize: duplicate language %q", entry.tag)
		}
		seen[entry.tag] = struct{}{}
		tags[i] = entry.tag
	}

	fallback := languages[0].messages
	sameDefault := len(current.languages) != 0 && current.languages[0].tag == tags[0]
	for i := range languages {
		entry := &languages[i]
		if sameDefault && entry.translate != nil {
			continue
		}
		m := messages{selected: entry.messages}
		if i != 0 {
			m.fallback = fallback
		}
		entry.translation = translation{translate: m.translate, writeTo: m.writeTo}
	}

	var matcher *cachedMatcher
	if len(tags) > 1 {
		matcher = &cachedMatcher{matcher: language.NewMatcher(tags)}
	}
	l.snapshot.Store(&catalog{
		matcher:        matcher,
		languages:      languages,
		maxHeaderBytes: current.maxHeaderBytes,
	})
	return nil
}

func (l *Localizer) current() *catalog {
	if c := l.snapshot.Load(); c != nil {
		return c
	}
	return &emptyCatalog
}

// Translator calls [Localizer.Translator] on the [Default] Localizer.
func Translator(header string) func(key string, args ...any) string {
	return Default().Translator(header)
}

// Translator selects a reusable translation function using an Accept-Language
// header. The function keeps the selected and default languages from selection
// time and is safe for concurrent use. If neither language has the requested
// message or the template fails, it returns the key.
// A single argument is the template data. Multiple arguments become []any,
// accessible with {{index . 0}}. With no arguments, the data is nil.
func (l *Localizer) Translator(header string) func(key string, args ...any) string {
	return l.current().selectTranslation(header).translate
}

// Writer calls [Localizer.Writer] on the [Default] Localizer.
func Writer(header string) func(w io.Writer, key string, args ...any) error {
	return Default().Writer(header)
}

// Writer selects a reusable function that renders directly to w. It selects
// languages and accepts template arguments in the same way as [Localizer.Translator].
// Rendering errors are returned and may leave partial output. Concurrent
// calls must use independent writers or synchronize access to w.
func (l *Localizer) Writer(header string) func(w io.Writer, key string, args ...any) error {
	return l.current().selectTranslation(header).writeTo
}

func (c *catalog) selectTranslation(header string) translation {
	if len(c.languages) == 0 {
		return emptyTranslation
	}
	index := 0
	if header != "" && (c.maxHeaderBytes == 0 || len(header) <= c.maxHeaderBytes) && c.matcher != nil {
		index = c.matcher.index(header)
	}
	return c.languages[index].translation
}
