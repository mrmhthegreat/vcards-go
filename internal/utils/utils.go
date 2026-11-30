// Package utils contains small shared helpers used across the application
// (the Go counterpart of Laravel's app/helpers.php).
package utils

import (
	"crypto/rand"
	"encoding/hex"
	"math/big"
	"regexp"
	"strings"
	"unicode"
)

var slugInvalid = regexp.MustCompile(`[^a-z0-9\-]+`)

// RandomString returns a cryptographically secure random hex string.
func RandomString(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

// RandomDigits returns a numeric string of the given length.
func RandomDigits(n int) string {
	const digits = "0123456789"
	out := make([]byte, n)
	for i := range out {
		idx, _ := rand.Int(rand.Reader, big.NewInt(int64(len(digits))))
		out[i] = digits[idx.Int64()]
	}
	return string(out)
}

// Slugify converts arbitrary text into a URL-safe alias
// (lowercase letters, digits and dashes only).
func Slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.Map(func(r rune) rune {
		switch {
		case unicode.Is(unicode.Latin, r) && unicode.IsLetter(r):
			return r
		case unicode.IsDigit(r):
			return r
		case r == ' ' || r == '-' || r == '_' || r == '.':
			return '-'
		}
		return -1
	}, s)
	s = slugInvalid.ReplaceAllString(s, "-")
	multiDash := regexp.MustCompile(`-+`)
	s = multiDash.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	if s == "" {
		s = "card"
	}
	return s
}

var reservedAliases = map[string]bool{
	"admin": true, "api": true, "assets": true, "blog": true, "contact": true,
	"dashboard": true, "faq": true, "forgot-password": true, "login": true,
	"logout": true, "pricing": true, "privacy-policy": true, "public": true,
	"register": true, "reset-password": true, "storage": true, "terms-conditions": true,
	"uploads": true, "payment": true, "nfc": true, "store": true,
	"en": true, "es": true, "fr": true, "de": true,
	"ar": true, "pt": true, "hi": true, "zh": true, "health": true, "robots.txt": true,
}

// IsReservedAlias reports whether an alias collides with a built-in route.
func IsReservedAlias(alias string) bool { return reservedAliases[strings.ToLower(alias)] }

// Truncate shortens s to max runes appending an ellipsis when cut.
func Truncate(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	if max <= 1 {
		return string(r[:max])
	}
	return strings.TrimSpace(string(r[:max-1])) + "…"
}

// MaskPhone normalises a phone number for display (keeps digits, + and spaces).
func CleanPhone(s string) string {
	var b strings.Builder
	for _, r := range strings.TrimSpace(s) {
		if (r >= '0' && r <= '9') || r == '+' || r == ' ' {
			b.WriteRune(r)
		}
	}
	return strings.TrimSpace(b.String())
}
