package cardview

import (
	"fmt"
	"html"
	"html/template"
	"strconv"
	"strings"
	"unicode"

	"github.com/mrmhthegreat/vcards-go/internal/i18n"
)

// FuncMap builds the template function set. Language-dependent helpers (t)
// are bound to the card's active language, mirroring Laravel's __() which
// resolves against the current session locale.
func FuncMap(lang string) template.FuncMap {
	return template.FuncMap{
		// initials returns up to two capital letters for avatar fallbacks;
		// rune-safe and never empty.
		"initials": func(s string) string {
			var out []rune
			for _, w := range strings.Fields(s) {
				if r := []rune(w); len(r) > 0 {
					out = append(out, unicode.ToUpper(r[0]))
				}
				if len(out) == 2 {
					break
				}
			}
			if len(out) == 0 {
				return "?"
			}
			return string(out)
		},
		// socialOf returns a non-nil SocialLink so templates never dereference nil.
		"socialOf": func(s *SocialLink) *SocialLink {
			if s == nil {
				return &SocialLink{}
			}
			return s
		},
		// socialURL normalises a user-entered link (adds https:// when missing).
		"socialURL": func(s string) string {
			s = strings.TrimSpace(s)
			if s == "" {
				return ""
			}
			if !strings.Contains(s, "://") {
				s = "https://" + s
			}
			return s
		},
		// waURL turns a phone number into a wa.me link; real URLs pass through.
		"waURL": func(s string) string {
			s = strings.TrimSpace(s)
			if s == "" {
				return ""
			}
			digits := strings.NewReplacer("+", "", " ", "", "-", "", "(", "", ")", "").Replace(s)
			if _, err := strconv.ParseUint(digits, 10, 64); err == nil {
				return "https://wa.me/" + digits
			}
			if !strings.Contains(s, "://") {
				s = "https://" + s
			}
			return s
		},
		// isRTL reports whether a language code is written right-to-left.
		"isRTL": func(lang string) bool {
			l := strings.ToLower(strings.ReplaceAll(lang, "_", "-"))
			l = strings.SplitN(l, "-", 2)[0]
			return l == "ar" || l == "fa" || l == "he" || l == "ur"
		},
		// seq replaces Blade's @for ($i = 0; $i < n; $i++): {{range seq 10}}…{{end}}.
		"seq": func(n int) []int {
			if n < 0 {
				n = 0
			}
			out := make([]int, n)
			for i := range out {
				out[i] = i
			}
			return out
		},
		// i18n: __('messages.x') — strip the file prefix, fall back to the key.
		"t": func(key string, args ...string) string {
			k := strings.TrimPrefix(key, "messages.")
			s := i18n.T(lang, k)
			if s == "" {
				s = key
			}
			return s
		},
		"raw": func(s any) template.HTML { return template.HTML(fmt.Sprint(s)) },
		// string helpers
		"ucwords":     func(s string) string { return titleWords(s) },
		"ucfirst":     func(s string) string { return firstUpper(s) },
		"upper":       strings.ToUpper,
		"lower":       strings.ToLower,
		"repl":        func(old, new, s string) string { return strings.ReplaceAll(s, old, new) },
		"strpos":      func(h, n string) bool { return strings.Contains(h, n) },
		"strcontains": func(h, n string) bool { return strings.Contains(h, n) },
		"striptags":   func(s string) string { return stripTags(s) },
		"trimsp":      strings.TrimSpace,
		"strlen":      func(s string) int { return len([]rune(s)) },
		"substrf":     func(s string, start, n int) string { return substr(s, start, n) },
		"slug": func(s, sep string) string {
			s = strings.ToLower(strings.TrimSpace(s))
			var b strings.Builder
			for _, r := range s {
				switch {
				case unicode.IsLetter(r) || unicode.IsDigit(r):
					b.WriteRune(r)
				default:
					b.WriteString(sep)
				}
			}
			out := strings.Trim(b.String(), sep)
			for strings.Contains(out, sep+sep) {
				out = strings.ReplaceAll(out, sep+sep, sep)
			}
			return out
		},
		"limit": func(s string, n int, dots string) string {
			r := []rune(s)
			if len(r) <= n {
				return s
			}
			return string(r[:n]) + dots
		},
		"nl2brf": func(s string) template.HTML {
			return template.HTML(strings.ReplaceAll(html.EscapeString(s), "\n", "<br>"))
		},
		"rawe": html.EscapeString,
		// numbers
		"currencyFmt": func(price any, decimals int, currency string) string {
			if currency == "" {
				currency = "$"
			}
			f := 0.0
			switch x := price.(type) {
			case float64:
				f = x
			case int:
				f = float64(x)
			case string:
				f, _ = strconv.ParseFloat(strings.TrimSpace(x), 64)
			}
			return currency + strconv.FormatFloat(f, 'f', decimals, 64)
		},
		"numfmt": func(v float64, n int) string {
			return strconv.FormatFloat(v, 'f', n, 64)
		},
		"floorf": mathFloor,
		"roundf": mathRound,
		"commas": func(v float64) string {
			return commafy(v)
		},
		"add":  func(a, b int) int { return a + b },
		"mod":  func(a, b int) int { return a % b },
		"maxv": mathMax,
		"minv": mathMin,
		"arrsum": func(xs []int) int {
			t := 0
			for _, x := range xs {
				t += x
			}
			return t
		},
		// dates
		"dtfmt":     func(layout string, v any) string { return dateFmt(layout, v) },
		"stamp":     func(v string) string { return v },
		"carbonFmt": func(v any, layout string) string { return carbonFormat(v, layout) },
		"year":      func(v string) string { return firstN(v, 4) },
		"dateParse": func(v any) string { return fmt.Sprint(v) },
		// arrays
		"idx": func(xs []string, i int) string {
			if i >= 0 && i < len(xs) {
				return xs[i]
			}
			return ""
		},
		"rangef": func(a, b int) []int {
			out := []int{}
			for i := a; i <= b; i++ {
				out = append(out, i)
			}
			return out
		},
		"firstOf": func(xs any) any {
			switch v := xs.(type) {
			case []template.HTML:
				if len(v) > 0 {
					return v[0]
				}
			}
			return nil
		},
		"truthy": func(v any) bool { return truthy(v) },
		// assets / media
		"assetDyn": func(p string) string { return "/" + strings.TrimPrefix(p, "/") },
		"mediaURL": func(m any) string {
			switch v := m.(type) {
			case Media:
				return v.URL
			case *Media:
				if v != nil {
					return v.URL
				}
			}
			return ""
		},
		"youtubeID": youtubeID,
		// forms
		"formOptions": func(opts []Option) template.HTML {
			var b strings.Builder
			for _, o := range opts {
				fmt.Fprintf(&b, `<option value="%s">%s</option>`, html.EscapeString(o.Value), html.EscapeString(o.Label))
			}
			return template.HTML(b.String())
		},
		// misc
		"sprint": func(f string, args ...any) string { return fmt.Sprintf(f, args...) },
		"tojson": func(v any) string { b, _ := jsonMarshal(v); return string(b) },
		"joinf":  strings.Join,
		"splitf": func(sep, s string) []string { return strings.Split(s, sep) },
		"isIOS":  isIOS,
		"dow":    dowName,
		"qrSvg": func(url string, size int) template.HTML {
			return template.HTML(qrSVG(url, size))
		},
		"randcolor": func() string { return "#6777ef" },
		"strpad":    func(s string, n int, pad string) string { return padLeft(s, n, pad) },
	}
}

func dowName(day int) string {
	names := map[int]string{1: "mon", 2: "tue", 3: "wed", 4: "thu", 5: "fri", 6: "sat", 7: "sun"}
	return names[day]
}

func titleWords(s string) string {
	prev := ' '
	return strings.Map(func(r rune) rune {
		if prev == ' ' || prev == '_' || prev == '-' || prev == '.' {
			prev = r
			return unicode.ToUpper(r)
		}
		prev = r
		return r
	}, s)
}

func firstUpper(s string) string {
	if s == "" {
		return s
	}
	r := []rune(s)
	r[0] = unicode.ToUpper(r[0])
	return string(r)
}

func stripTags(s string) string {
	var b strings.Builder
	inTag := false
	for _, r := range s {
		switch {
		case r == '<':
			inTag = true
		case r == '>':
			inTag = false
		case !inTag:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func substr(s string, start, n int) string {
	r := []rune(s)
	if start < 0 {
		start = len(r) + start
	}
	if start < 0 || start >= len(r) {
		return ""
	}
	end := start + n
	if end > len(r) {
		end = len(r)
	}
	return string(r[start:end])
}

func firstN(s string, n int) string {
	if len(s) >= n {
		return s[:n]
	}
	return s
}

func youtubeID(url string) string {
	// https://www.youtube.com/watch?v=ID / youtu.be/ID / embed/ID
	for _, prefix := range []string{"watch?v=", "youtu.be/", "embed/", "shorts/"} {
		if i := strings.Index(url, prefix); i >= 0 {
			rest := url[i+len(prefix):]
			if j := strings.IndexAny(rest, "&?/"); j >= 0 {
				rest = rest[:j]
			}
			return rest
		}
	}
	return url
}

func commafy(v float64) string {
	s := strconv.FormatFloat(v, 'f', 2, 64)
	parts := strings.Split(s, ".")
	intPart := parts[0]
	var groups []string
	for len(intPart) > 3 {
		groups = append([]string{intPart[len(intPart)-3:]}, groups...)
		intPart = intPart[:len(intPart)-3]
	}
	groups = append([]string{intPart}, groups...)
	return strings.Join(groups, ",") + "." + parts[1]
}

func padLeft(s string, n int, pad string) string {
	for len(s) < n {
		s = pad + s
	}
	return s
}

func truthy(v any) bool {
	switch x := v.(type) {
	case nil:
		return false
	case string:
		return x != ""
	case bool:
		return x
	case int:
		return x != 0
	case template.HTML:
		return x != ""
	}
	return true
}
