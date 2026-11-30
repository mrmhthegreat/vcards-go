// Package i18n provides the translation catalogs for the interface — the
// counterpart of Laravel's lang/ directory (16 languages in the original).
// Catalogs are embedded JSON files with dotted keys and {placeholders}.
package i18n

import (
	"embed"
	"encoding/json"
	"strings"
	"sync"
)

//go:embed locales/*.json
var localeFS embed.FS

// Languages lists the supported interface languages.
var Languages = []struct{ Code, Label, Flag string }{
	{"en", "English", "US"},
	{"es", "Español", "ES"},
	{"fr", "Français", "FR"},
	{"de", "Deutsch", "DE"},
	{"pt", "Português", "PT"},
	{"ar", "العربية", "AR"},
	{"hi", "हिन्दी", "IN"},
	{"zh", "中文", "CN"},
	{"it", "Italiano", "IT"},
	{"tr", "Türkçe", "TR"},
	{"ru", "Русский", "RU"},
	{"vi", "Tiếng Việt", "VN"},
	{"fa", "فارسی", "IR"},
}

var (
	mu       sync.RWMutex
	catalogs = map[string]map[string]string{}
)

func load(lang string) (map[string]string, bool) {
	mu.RLock()
	if c, ok := catalogs[lang]; ok {
		mu.RUnlock()
		return c, true
	}
	mu.RUnlock()

	raw, err := localeFS.ReadFile("locales/" + lang + ".json")
	if err != nil {
		return nil, false
	}
	var c map[string]string
	if err := json.Unmarshal(raw, &c); err != nil {
		return nil, false
	}
	mu.Lock()
	catalogs[lang] = c
	mu.Unlock()
	return c, true
}

// Has reports whether a language catalog exists.
func Has(lang string) bool {
	_, ok := load(strings.ToLower(strings.TrimSpace(lang)))
	return ok
}

// T translates key for the given language, falling back to English, then to
// the key itself. Placeholders like {name} are replaced from args which
// alternate key, value.
func T(lang, key string, args ...string) string {
	lang = strings.ToLower(strings.TrimSpace(lang))
	if lang == "" || lang == "en" {
		if c, ok := load("en"); ok {
			if v, ok := c[key]; ok {
				return subst(v, args...)
			}
		}
		return key
	}
	if c, ok := load(lang); ok {
		if v, ok := c[key]; ok {
			return subst(v, args...)
		}
	}
	if c, ok := load("en"); ok {
		if v, ok := c[key]; ok {
			return subst(v, args...)
		}
	}
	return key
}

// TF returns a translation func bound to a language (for templates).
func TF(lang string) func(string, ...string) string {
	return func(key string, args ...string) string {
		return T(lang, key, args...)
	}
}

func subst(v string, args ...string) string {
	for i := 0; i+1 < len(args); i += 2 {
		v = strings.ReplaceAll(v, "{"+args[i]+"}", args[i+1])
	}
	return v
}

// Label returns the display label of a language code.
func Label(code string) string {
	for _, l := range Languages {
		if l.Code == code {
			return l.Label
		}
	}
	return code
}
