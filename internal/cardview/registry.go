package cardview

import (
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"strings"
	"sync"

	"github.com/mrmhthegreat/vcards-go/internal/templates"
)

// partialFiles maps the converted partial files to the template names the
// converted pages @include them by.
var partialFiles = map[string]string{
	"cardviews/partials/appointment.tmpl":     "card-appointment",
	"cardviews/partials/contact-request.tmpl": "card-contact-request",
	"cardviews/partials/product-buy.tmpl":     "card-product-buy",
	"cardviews/partials/password.tmpl":        "card-password",
	"cardviews/partials/templates.tmpl":       "card-jstemplates", // jsrender blocks
	// Studio template family (vcard43..vcard50): one shared body, many looks
	"cardviews/partials/studio-icons.tmpl":    "card-studio-icons",
	"cardviews/partials/studio.tmpl":          "card-studio",
	"cardviews/partials/studio-products.tmpl": "card-studio-products",
}

// handWritten are small helpers written directly in Go instead of being
// converted from Blade (the language flag item partial).
var handWritten = map[string]string{
	// default Studio look; each vcard43..50 page overrides it
	"studio-variant": "aurora",
	"lang-flag":      `<img src="{{if .FlagImage}}/{{.FlagImage}}{{else if .ImageUrl}}/{{.ImageUrl}}{{end}}" class="me-1" />`,
}

// Registry parses the converted card templates on demand, one template set
// per (language, page): html/template resolves FuncMap names at parse time,
// and the t() helper must follow the card's active session language exactly
// like Laravel's __().
type Registry struct {
	sources map[string]string // "kind/name" -> template source
	mu      sync.Mutex
	sets    map[string]*template.Template // "lang|kind/name" -> parsed set
}

// NewRegistry loads every template source and pre-parses nothing.
func NewRegistry() (*Registry, error) {
	reg := &Registry{
		sources: map[string]string{},
		sets:    map[string]*template.Template{},
	}
	files, err := fs.Glob(templates.CardViews, "cardviews/*/*.tmpl")
	if err != nil {
		return nil, err
	}
	for _, f := range files {
		parts := strings.Split(strings.TrimPrefix(f, "cardviews/"), "/")
		kind, name := parts[0], strings.TrimSuffix(parts[1], ".tmpl")
		src, err := fs.ReadFile(templates.CardViews, f)
		if err != nil {
			return nil, err
		}
		reg.sources[kind+"/"+name] = string(src)
	}
	if _, ok := reg.sources["vcard/vcard1"]; !ok {
		return nil, fmt.Errorf("card templates not found in embed FS")
	}
	return reg, nil
}

// Names lists every discovered page key.
func (r *Registry) Names() []string {
	out := make([]string, 0, len(r.sources))
	for k := range r.sources {
		out = append(out, k)
	}
	return out
}

// base builds the shared partial base for one language.
func (r *Registry) base(lang string) (*template.Template, error) {
	base := template.New("base").Funcs(FuncMap(lang))
	for pf, includeName := range partialFiles {
		src, err := fs.ReadFile(templates.CardViews, pf)
		if err != nil {
			return nil, fmt.Errorf("read partial %s: %w", pf, err)
		}
		if _, err := base.New(includeName).Parse(string(src)); err != nil {
			return nil, fmt.Errorf("parse partial %s: %w", pf, err)
		}
	}
	for name, src := range handWritten {
		if _, err := base.New(name).Parse(src); err != nil {
			return nil, fmt.Errorf("parse helper %s: %w", name, err)
		}
	}
	// the vcard11 app layout includes the header partial by name
	if hdr, ok := r.sources["vcard11/header"]; ok {
		if _, err := base.New("vcard11-header").Parse(hdr); err != nil {
			return nil, fmt.Errorf("parse vcard11 header: %w", err)
		}
	}
	// default empty definitions for vcard11 sections
	for _, name := range []string{"v11-page_css", "v11-page_name", "v11-content", "v11-page_js"} {
		if _, err := base.New(name).Parse(""); err != nil {
			return nil, fmt.Errorf("parse helper %s: %w", name, err)
		}
	}
	return base, nil
}

func (r *Registry) set(lang, key string) (*template.Template, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	cacheKey := lang + "|" + key
	if t, ok := r.sets[cacheKey]; ok {
		return t, nil
	}
	base, err := r.base(lang)
	if err != nil {
		return nil, err
	}
	t, err := base.Clone()
	if err != nil {
		return nil, err
	}
	src, ok := r.sources[key]
	if !ok {
		return nil, fmt.Errorf("card template %s not found", key)
	}

	if strings.Contains(src, "@extends('vcardTemplates.vcard11.app')") {
		appSrc, ok := r.sources["vcard11/app"]
		if !ok {
			return nil, fmt.Errorf("vcard11/app layout not found")
		}
		pageCSS, pageName, content, pageJS := extractVcard11Sections(src)
		if _, err := t.New("v11-page_css").Parse(pageCSS); err != nil {
			return nil, fmt.Errorf("parse v11-page_css into %s: %w", key, err)
		}
		if _, err := t.New("v11-page_name").Parse(pageName); err != nil {
			return nil, fmt.Errorf("parse v11-page_name into %s: %w", key, err)
		}
		if _, err := t.New("v11-content").Parse(content); err != nil {
			return nil, fmt.Errorf("parse v11-content into %s: %w", key, err)
		}
		if _, err := t.New("v11-page_js").Parse(pageJS); err != nil {
			return nil, fmt.Errorf("parse v11-page_js into %s: %w", key, err)
		}
		if _, err := t.New("page").Parse(appSrc); err != nil {
			return nil, fmt.Errorf("parse vcard11 app into %s: %w", key, err)
		}
	} else {
		if _, err := t.New("page").Parse(src); err != nil {
			return nil, fmt.Errorf("parse %s (lang %s): %w", key, lang, err)
		}
	}

	r.sets[cacheKey] = t
	return t, nil
}

func extractVcard11Sections(src string) (pageCSS, pageName, content, pageJS string) {
	pageCSS = extractSection(src, "page_css")
	pageName = extractSection(src, "page_name")

	const contentTag = "@section('content')"
	const endTag = "@endsection"

	cIdx := strings.Index(src, contentTag)
	if cIdx != -1 {
		start := cIdx + len(contentTag)
		eIdx := strings.Index(src[start:], endTag)
		if eIdx != -1 {
			content = src[start : start+eIdx]
			pageJS = strings.TrimSpace(src[start+eIdx+len(endTag):])
		} else {
			content = src[start:]
		}
	}
	return
}

func extractSection(src, name string) string {
	tag := "@section('" + name + "')"
	const endTag = "@endsection"
	idx := strings.Index(src, tag)
	if idx == -1 {
		return ""
	}
	start := idx + len(tag)
	end := strings.Index(src[start:], endTag)
	if end == -1 {
		return ""
	}
	return src[start : start+end]
}

// Execute renders a page with the card's active language into w.
func (r *Registry) Execute(w io.Writer, lang, kind, name string, data any) error {
	if lang == "" {
		lang = "en"
	}
	t, err := r.set(lang, kind+"/"+name)
	if err != nil {
		return err
	}
	return t.ExecuteTemplate(w, "page", data)
}

// Src returns the raw source of a page (testing only).
func (r *Registry) Src(key string) string { return r.sources[key] }

// ExecuteSrc parses+renders an ad-hoc source (testing only).
func (r *Registry) ExecuteSrc(w io.Writer, lang, src string, data any) (n int, err error) {
	if lang == "" {
		lang = "en"
	}
	base, err := r.base(lang)
	if err != nil {
		return 0, err
	}
	t, err := base.Clone()
	if err != nil {
		return 0, err
	}
	if _, err := t.New("page").Parse(src); err != nil {
		return 0, fmt.Errorf("parse: %w", err)
	}
	return 0, t.ExecuteTemplate(w, "page", data)
}
