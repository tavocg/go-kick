// Package i18n registers the example's translations at startup.
package i18n

import "github.com/tavocg/go-kick/localize"

func register(tag string, messages map[string]string) {
	if err := localize.AddLanguages(map[string]map[string]string{tag: messages}); err != nil {
		panic(err)
	}
}
