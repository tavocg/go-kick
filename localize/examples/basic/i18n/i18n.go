// Package i18n loads the example's translations.
package i18n

import "github.com/tavocg/go-kick/localize"

// Load builds the localizer once at application startup.
func Load() (*localize.Localizer, error) {
	return localize.NewLocalizer(map[string]map[string]string{
		"en": en(),
		"es": es(),
	})
}
