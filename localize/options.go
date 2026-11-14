package localize

import "fmt"

// LocalizerOpt configures a Localizer during construction.
type LocalizerOpt func(*Localizer) error

// WithMaxHeaderBytes sets the maximum Accept-Language header length in bytes.
// The default is 1024. Zero disables the limit; negative values cause
// NewLocalizer to return an error. Oversized headers use the default language.
func WithMaxHeaderBytes(limit int) LocalizerOpt {
	return func(l *Localizer) error {
		if limit < 0 {
			return fmt.Errorf("localize: header byte limit must not be negative: %d", limit)
		}
		l.maxHeaderBytes = limit
		return nil
	}
}
