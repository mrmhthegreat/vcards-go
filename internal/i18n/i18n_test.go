package i18n

import "testing"

func TestTranslateEnglish(t *testing.T) {
	if got := T("en", "common.name"); got != "Name" {
		t.Fatalf("en common.name = %q", got)
	}
	// original-card catalog keys
	if got := T("en", "vcard.term_policy"); got == "vcard.term_policy" {
		t.Fatalf("en vcard.term_policy missing")
	}
}

func TestTranslateSpanish(t *testing.T) {
	if got := T("es", "common.name"); got == "common.name" {
		t.Fatalf("es common.name missing")
	}
	// key missing in Spanish falls back to English, then key
	if got := T("es", "definitely.missing.key"); got != "definitely.missing.key" {
		t.Fatalf("missing key should return itself, got %q", got)
	}
}

func TestPlaceholders(t *testing.T) {
	got := T("en", "dash.welcome", "name", "Ada")
	if got != "Welcome back, Ada" {
		t.Fatalf("placeholder substitution = %q", got)
	}
}

func TestUnknownLanguageFallsBackToEnglish(t *testing.T) {
	if got := T("xx", "common.name"); got != "Name" {
		t.Fatalf("xx fallback = %q", got)
	}
}

func TestAllCatalogsHaveCoreKeys(t *testing.T) {
	core := []string{
		"common.name", "common.email", "common.save",
		"vcard.term_policy", "form.enter_name",
	}
	for _, lang := range []string{"en", "es", "fr", "de", "pt", "ar", "hi", "zh", "it", "tr", "ru", "vi", "fa"} {
		if !Has(lang) {
			t.Errorf("catalog %s should exist", lang)
		}
		for _, key := range core {
			if T(lang, key) == key {
				t.Errorf("catalog %s missing key %s", lang, key)
			}
		}
	}
}

func TestLabel(t *testing.T) {
	if Label("de") != "Deutsch" {
		t.Fatalf("de label = %q", Label("de"))
	}
	if Label("nope") != "nope" {
		t.Fatal("unknown label should return the code")
	}
}
