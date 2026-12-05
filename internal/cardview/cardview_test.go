package cardview

import (
	"strings"
	"testing"
)

// TestAllTemplatesParse walks every converted template and parses it with the
// full FuncMap. This is the conversion safety net: any Blade construct the
// converter mangled shows up here as a parse error.
func TestAllTemplatesParse(t *testing.T) {
	reg, err := NewRegistry()
	if err != nil {
		t.Fatalf("registry: %v", err)
	}
	if len(reg.sources) < 150 {
		t.Fatalf("expected >=150 template sources, got %d", len(reg.sources))
	}
	var errs []string
	for _, key := range reg.Names() {
		kind := key[:strings.IndexByte(key, '/')]
		name := key[strings.IndexByte(key, '/')+1:]
		if _, err := reg.set("en", key); err != nil {
			errs = append(errs, err.Error())
		}
		_ = kind
		_ = name
	}
	if len(errs) > 0 {
		t.Fatalf("%d/%d templates failed to parse:\n%s",
			len(errs), len(reg.sources), strings.Join(errs, "\n"))
	}
}

// TestRenderSmoke renders a fully populated view through a few
// representative templates to catch runtime field mismatches.
func TestRenderSmoke(t *testing.T) {
	reg, err := NewRegistry()
	if err != nil {
		t.Fatalf("registry: %v", err)
	}
	v := &View{
		V: &V{
			ID: 1, UrlAlias: "demo", Name: "Demo Card", Occupation: "Demo",
			FirstName: "Demo", LastName: "User", Email: "d@e.co", Phone: "+1",
			Location: "Lahore", Description: "hello", LanguageEnable: 1,
			DefaultLangISO: "en", DefaultLangName: "English", HasContactData: true,
			CoverType: 0, CoverUrl: "/x.jpg", ProfileUrl: "/p.jpg",
		},
		MS:          Sections{Services: "1", Products: "1", ContactList: "1"},
		BDT:         []BDTRow{{1, "mon", "09:00 - 17:00"}, {2, "tue", ""}},
		R:           Routes{AddContact: "/add-contact/1"},
		SocialLinks: nil,
		Animations:  ANIMATIONS,
		CustomQR:    CustomQR{Style: "square"},
		Dynamic:     &Dynamic{PrimaryColor: "#358ef4"},
	}
	v.V.Blogs = []Blog{{ID: 1, Title: "T", Description: "D", BlogURL: "/b"}}
	v.V.Services = []Service{{ID: 1, Name: "S", Description: "d"}}
	v.V.Products = []Product{{ID: 1, Name: "P", Price: 9, CoverUrl: "/c", Currency: &Currency{CurrencyCode: "USD", CurrencyIcon: "$"}}}
	v.V.Gallery = []GalleryFile{{GalleryImage: "/g", Type: 0, Ext: "png", CategoryName: "C"}}
	v.V.GroupedGallery = []GalleryGroup{{Category: "C", Items: v.V.Gallery}}
	v.V.Testimonials = []Testimonial{{Name: "T", Description: "d"}}
	v.V.BusinessHours = []BusinessHour{{1, "09:00", "17:00"}}
	v.V.BlogsReversed = v.V.Blogs
	v.PaymentLinks = []PaymentLink{{Label: "Pay", LinkURL: "upi://x", DisplayType: 2}}

	for _, key := range []string{
		"vcard/vcard1", "vcard/vcard22", "oldvcard/vcard12", "vcard/vcard42",
		"vcard11/index", "vcard11/blog", "vcard11/contact", "vcard11/resume", "products/vcard11",
	} {
		var sb strings.Builder
		if err := reg.Execute(&sb, "en", key[:strings.IndexByte(key, '/')], key[strings.IndexByte(key, '/')+1:], v); err != nil {
			t.Errorf("render %s: %v", key, err)
		}
		rendered := sb.String()
		if !strings.Contains(rendered, "Demo Card") && !strings.Contains(rendered, "DEMO USER") && !strings.Contains(rendered, "Demo") {
			t.Errorf("%s: card name missing in output", key)
		}
		if strings.Contains(rendered, "@extends") {
			t.Errorf("%s: output still contains unrendered Blade @extends", key)
		}
		if strings.Contains(rendered, "@section") {
			t.Errorf("%s: output still contains unrendered Blade @section", key)
		}
		if !strings.HasPrefix(strings.TrimSpace(rendered), "<!DOCTYPE html>") && !strings.HasPrefix(strings.TrimSpace(rendered), "<html") {
			t.Errorf("%s: output should be complete HTML document, got prefix: %.50s", key, rendered)
		}
	}
}
