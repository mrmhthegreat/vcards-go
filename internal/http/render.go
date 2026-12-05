// Package http contains the Gin wiring: template rendering, middleware,
// route registration and the request handlers (the Go counterpart of
// Laravel's app/Http folder plus routes/web.php and routes/api.php).
package http

import (
	"bytes"
	"fmt"
	"html/template"
	"io/fs"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/mrmhthegreat/vcards-go/internal/config"
	"github.com/mrmhthegreat/vcards-go/internal/i18n"
	"github.com/mrmhthegreat/vcards-go/internal/models"
	"github.com/mrmhthegreat/vcards-go/internal/templates"
)

// Renderer parses every page template against its layout, exactly like
// Blade's @extends/@yield("content") composition.
type Renderer struct {
	pages map[string]*template.Template
	cfg   *config.Config
}

// layoutOf maps each page name to the layout it extends.
var layoutOf = map[string]string{
	// front site
	"front/home": "front", "front/pricing": "front", "front/contact": "front",
	"front/faq": "front", "front/blog": "front", "front/blog_show": "front",
	"front/page": "front", "errors/404": "front", "errors/500": "front",
	// auth
	"auth/login": "auth", "auth/register": "auth", "auth/forgot": "auth", "auth/reset": "auth",
	// user dashboard
	"dashboard/index": "app", "dashboard/cards": "app", "dashboard/card_create": "app",
	"dashboard/card_edit": "app", "dashboard/profile": "app", "dashboard/subscription": "app",
	"dashboard/section_services": "app", "dashboard/section_products": "app",
	"dashboard/section_gallery": "app", "dashboard/section_blogs": "app",
	"dashboard/section_testimonials": "app", "dashboard/section_links": "app",
	"dashboard/section_social": "app", "dashboard/section_hours": "app",
	"dashboard/section_enquiries": "app", "dashboard/card_analytics": "app",
	"dashboard/card_qr": "app",
	// admin
	"admin/index": "admin", "admin/users": "admin", "admin/cards": "admin",
	"admin/plans": "admin", "admin/plan_form": "admin", "admin/transactions": "admin",
	"admin/settings": "admin", "admin/cms": "admin", "admin/enquiries": "admin",
	// payments
	"payments/manual": "bare", "payments/simulated": "bare", "payments/razorpay": "bare",
	// public vcard
	"vcards/t1": "card", "vcards/t2": "card", "vcards/t3": "card",
	"vcards/t4": "card", "vcards/theme": "card", "vcards/lock": "card",
	"store/public": "store",
	// new feature pages
	"dashboard/section_appointments": "app",
	"dashboard/nfc_orders":           "app",
	"dashboard/stores":               "app", "dashboard/store_form": "app",
	"dashboard/store_products": "app", "dashboard/store_categories": "app",
	"dashboard/store_orders": "app", "dashboard/affiliate": "app",
	"admin/appointments": "admin", "admin/stores": "admin",
	"admin/nfc_orders": "admin", "admin/nfc_cards": "admin", "admin/affiliates": "admin",
	"front/nfc": "front",
}

// NewRenderer parses all templates.
func NewRenderer(cfg *config.Config) (*Renderer, error) {
	r := &Renderer{pages: map[string]*template.Template{}, cfg: cfg}

	funcs := template.FuncMap{
		// dict helper to build maps inline in templates
		"dict": func(kv ...any) map[string]any {
			m := map[string]any{}
			for i := 0; i+1 < len(kv); i += 2 {
				if k, ok := kv[i].(string); ok {
					m[k] = kv[i+1]
				}
			}
			return m
		},
		"add": func(a, b any) int64 { return toInt(a) + toInt(b) },
		"sub": func(a, b any) int64 { return toInt(a) - toInt(b) },
		"mul": func(a, b any) int64 { return toInt(a) * toInt(b) },
		"div": func(a, b any) int64 {
			if toInt(b) == 0 {
				return 0
			}
			return toInt(a) / toInt(b)
		},
		"seq": func(n any) []int64 {
			count := int(toInt(n))
			out := make([]int64, count)
			for i := range out {
				out[i] = int64(i + 1)
			}
			return out
		},
		// initial returns the first letter of s, safe for empty strings and
		// multi-byte scripts (slice on bytes would split a UTF-8 character).
		"initial": func(s string) string {
			r := []rune(strings.TrimSpace(s))
			if len(r) == 0 {
				return "?"
			}
			return strings.ToUpper(string(r[0]))
		},
		"lower":     strings.ToLower,
		"upper":     strings.ToUpper,
		"hasPrefix": strings.HasPrefix,
		"hasSuffix": strings.HasSuffix,
		"truncate": func(s string, n int) string {
			if len(s) <= n {
				return s
			}
			return s[:n] + "…"
		},
		"nl2br": func(s string) template.HTML {
			esc := template.HTMLEscapeString(s)
			return template.HTML(strings.ReplaceAll(esc, "\n", "<br>"))
		},
		// status label helpers for the v14 feature tables
		"StatusLabel":           models.AptStatusLabel,
		"NfcStatusLabel":        models.NfcStatusLabel,
		"StoreOrderStatusLabel": models.StoreOrderStatusLabel,
	}

	for page, layout := range layoutOf {
		// "include" executes a named template dynamically and returns safe
		// HTML — the standard trick since template names must be constants.
		// It resolves through `self` at execution time.
		var self *template.Template
		funcs["include"] = func(name string, data any) template.HTML {
			var buf bytes.Buffer
			if self == nil {
				return ""
			}
			if err := self.ExecuteTemplate(&buf, name, data); err != nil {
				return template.HTML("<!-- include " + template.HTMLEscapeString(name) + " failed -->")
			}
			return template.HTML(buf.String())
		}

		base := template.New("layout").Funcs(funcs)
		// layout + shared partials + the page itself
		parsed, err := base.ParseFS(templates.Views,
			"views/layouts/"+layout+".tmpl",
			"views/partials/*.tmpl",
			"views/"+page+".tmpl",
		)
		if err != nil {
			return nil, fmt.Errorf("template %s: %w", page, err)
		}
		self = parsed
		r.pages[page] = parsed
	}
	return r, nil
}

// toInt normalises numeric template arguments (int/int64/float...) to int64.
func toInt(v any) int64 {
	switch n := v.(type) {
	case int:
		return int64(n)
	case int8:
		return int64(n)
	case int16:
		return int64(n)
	case int32:
		return int64(n)
	case int64:
		return n
	case uint:
		return int64(n)
	case uint8:
		return int64(n)
	case uint16:
		return int64(n)
	case uint32:
		return int64(n)
	case uint64:
		return int64(n)
	case float32:
		return int64(n)
	case float64:
		return int64(n)
	}
	return 0
}

// Flash is a one-shot notice rendered from the session.
type Flash struct {
	Success string
	Error   string
}

// PageData is the payload every template receives.
type PageData struct {
	Title   string
	AppName string
	AppURL  string
	User    *models.User
	Lang    string
	CSRF    string
	Flash   Flash
	Path    string
	Year    int
	Data    map[string]any
}

// Tr translates a key for the page's language — a method (not a func field)
// so templates can call it with arguments: {{.Tr "nav.pricing"}}.
func (p PageData) Tr(key string, args ...string) string {
	return i18n.T(p.Lang, key, args...)
}

// Render executes a page template with the standard payload merged in.
func (r *Renderer) Render(c *gin.Context, status int, page string, data map[string]any) {
	tpl, ok := r.pages[page]
	if !ok {
		c.String(http.StatusInternalServerError, "template not found: %s", page)
		return
	}
	user, _ := c.Get("currentUser")
	u, _ := user.(*models.User)

	lang := c.GetString("lang")
	if lang == "" {
		lang = "en"
	}

	pd := PageData{
		Title: r.cfg.AppName, AppName: r.cfg.AppName, AppURL: r.cfg.AppURL,
		User: u, Lang: lang, CSRF: c.GetString("csrf"),
		Flash: popFlash(c), Path: c.Request.URL.Path,
		Year: currentYear(), Data: data,
	}
	if data != nil {
		if t, ok := data["Title"].(string); ok && t != "" {
			pd.Title = t + " · " + r.cfg.AppName
		}
	}

	c.Status(status)
	if err := tpl.ExecuteTemplate(c.Writer, "layout", pd); err != nil {
		fmt.Printf("template execute %s failed: %v\n", page, err)
	}
}

// popFlash reads and clears the flash notices from the session.
func popFlash(c *gin.Context) Flash {
	f := Flash{}
	if v, ok := c.Get("flashSuccess"); ok {
		f.Success, _ = v.(string)
	}
	if v, ok := c.Get("flashError"); ok {
		f.Error, _ = v.(string)
	}
	return f
}

// JSONError is the API error envelope.
type JSONError struct {
	Message string            `json:"message"`
	Errors  map[string]string `json:"errors,omitempty"`
}

// StaticHandler serves the embedded css/js at /assets/.
func StaticHandler() http.Handler {
	sub, err := fs.Sub(templates.Static, "static")
	if err != nil {
		panic(err)
	}
	return http.StripPrefix("/assets/", http.FileServer(http.FS(sub)))
}
