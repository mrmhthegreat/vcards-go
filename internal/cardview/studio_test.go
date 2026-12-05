package cardview

import (
	"strings"
	"testing"
)

var studioVariants = map[string]string{
	"vcard43": "aurora", "vcard44": "velvet", "vcard45": "paper", "vcard46": "coastline",
	"vcard47": "sunset", "vcard48": "graphite", "vcard49": "verdant", "vcard50": "quartz",
}

func renderPage(t *testing.T, reg *Registry, kind, name string, v *View) string {
	t.Helper()
	var sb strings.Builder
	if err := reg.Execute(&sb, "en", kind, name, v); err != nil {
		t.Fatalf("render %s/%s: %v", kind, name, err)
	}
	return sb.String()
}

func TestStudioFullCard(t *testing.T) {
	reg, err := NewRegistry()
	if err != nil {
		t.Fatal(err)
	}
	for name, variant := range studioVariants {
		out := renderPage(t, reg, "vcard", name, sampleView())
		for _, want := range []string{
			`data-variant="` + variant + `"`,
			`href="/demo/vcf"`,            // real save-contact endpoint
			`action="/demo/enquiry"`,      // real enquiry endpoint
			`action="/demo/appointments"`, // real booking endpoint
			`name="_token"`,               // CSRF on every form
			`/demo/qr.png`,                // QR comes from the Go endpoint
			`id="services"`, `id="products"`, `id="gallery"`, `id="hours"`,
			`/assets/css/studio.css`, `/assets/js/studio.js`,
			`<!DOCTYPE html>`,
		} {
			if !strings.Contains(out, want) {
				t.Errorf("%s: output missing %q", name, want)
			}
		}
		// no untranslated i18n keys may leak into the page
		for _, bad := range []string{"studio.", "vcard.", "common.", "messages."} {
			if strings.Contains(strings.ReplaceAll(out, "/assets/", ""), ">"+bad) {
				t.Errorf("%s: untranslated key shown to visitor (%q)", name, bad)
			}
		}
	}
}

func TestStudioMinimalCard(t *testing.T) {
	reg, err := NewRegistry()
	if err != nil {
		t.Fatal(err)
	}
	for name := range studioVariants {
		// a brand-new card: nothing filled in, no sections row, no social row
		v := &View{V: &V{ID: 1, UrlAlias: "min", Name: "Min"}, R: Routes{AddContact: "/min/vcf"}}
		out := renderPage(t, reg, "vcard", name, v)
		if !strings.Contains(out, ">Min<") && !strings.Contains(out, "Min") {
			t.Errorf("%s: name not rendered", name)
		}
		for _, absent := range []string{`id="services"`, `id="gallery"`, `id="appointments"`, `id="contact"`, `class="sv-social"`} {
			if strings.Contains(out, absent) {
				t.Errorf("%s: empty card should not render %s", name, absent)
			}
		}
		// avatar falls back to initials when there is no photo
		if !strings.Contains(out, "<span>M</span>") {
			t.Errorf("%s: expected initials fallback in the avatar", name)
		}
		renderPage(t, reg, "products", name, v)
	}
}

func TestStudioPlanGating(t *testing.T) {
	reg, err := NewRegistry()
	if err != nil {
		t.Fatal(err)
	}
	v := sampleView()
	v.Feat = Features{} // a plan with nothing enabled
	out := renderPage(t, reg, "vcard", "vcard43", v)
	for _, hidden := range []string{`id="services"`, `id="products"`, `id="gallery"`, `id="testimonials"`, `id="blogs"`, `id="appointments"`, `class="sv-social"`} {
		if strings.Contains(out, hidden) {
			t.Errorf("section %s must be hidden when the plan does not include it", hidden)
		}
	}
	// the always-available basics stay
	for _, shown := range []string{`id="info"`, `id="hours"`, `href="/demo/vcf"`} {
		if !strings.Contains(out, shown) {
			t.Errorf("%s should still render on any plan", shown)
		}
	}
}

func TestStudioBrandColour(t *testing.T) {
	reg, err := NewRegistry()
	if err != nil {
		t.Fatal(err)
	}
	// builder default and the "no dynamic row" fallback both mean "not customised"
	v := sampleView()
	out := renderPage(t, reg, "vcard", "vcard44", v)
	if strings.Contains(out, "--u-accent") {
		t.Error("default colours must not override the variant's own accent")
	}
	v.V.PrimaryColor = "#e11d48"
	out = renderPage(t, reg, "vcard", "vcard44", v)
	if !strings.Contains(out, "--u-accent:#e11d48") {
		t.Error("owner's brand colour should become the accent")
	}
}

func TestStudioBranding(t *testing.T) {
	reg, err := NewRegistry()
	if err != nil {
		t.Fatal(err)
	}
	v := sampleView()
	v.Setting.AppName = "AcmeCards"
	// plan without advanced options: "Made by" always shown
	v.Feat.Advanced = nil
	if out := renderPage(t, reg, "vcard", "vcard43", v); !strings.Contains(out, "AcmeCards") {
		t.Error("free plan must show the Made-by footer")
	}
	// plan allowing hide_branding and the card opted in (branding=1): hidden
	v.Feat.Advanced = &AdvancedFeat{HideBranding: true}
	v.V.Branding = 1
	if out := renderPage(t, reg, "vcard", "vcard43", v); strings.Contains(out, "AcmeCards") {
		t.Error("Made-by must be hidden when the plan allows it and the card opted in")
	}
}

func TestStudioRTL(t *testing.T) {
	reg, err := NewRegistry()
	if err != nil {
		t.Fatal(err)
	}
	v := sampleView()
	v.LangSession = "ar"
	if out := renderPage(t, reg, "vcard", "vcard43", v); !strings.Contains(out, `dir="rtl"`) {
		t.Error("Arabic cards must render right-to-left")
	}
}

func TestStudioProductPage(t *testing.T) {
	reg, err := NewRegistry()
	if err != nil {
		t.Fatal(err)
	}
	for name := range studioVariants {
		out := renderPage(t, reg, "products", name, sampleView())
		if !strings.Contains(out, "sv-shop-item") || !strings.Contains(out, "Brand starter kit") {
			t.Errorf("%s: product page did not list the card's products", name)
		}
		if !strings.Contains(out, "$490.00") {
			t.Errorf("%s: price should use the currency symbol", name)
		}
	}
}
