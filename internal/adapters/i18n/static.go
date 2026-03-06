package i18n

import (
	"context"

	corei18n "github.com/RevoTale/humming-cms/runtime/i18n"
)

type static struct {
	locales []string
}

func NewStatic(locales []string) corei18n.Service {
	return static{locales: locales}
}

func (s static) Translate(_ context.Context, locale string, key string, _ map[string]any) string {
	return locale + ":" + key
}

func (s static) SupportedLocales() []string {
	return append([]string(nil), s.locales...)
}
