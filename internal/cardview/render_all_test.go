package cardview

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// bladeLeftover matches Laravel Blade/PHP directives that must never reach a
// visitor's browser (CSS at-rules like @media are intentionally not matched).
var bladeLeftover = regexp.MustCompile(`@(extends|section|for|foreach|forelse|while|if|elseif|endif|endfor|endforeach|php|json|include|csrf)\b|\{!!|\$loop->|\\Illuminate`)

var jsPasswordFlag = regexp.MustCompile(`let password = "[^"]+"`)

// sampleView builds a fully populated card so every section of every
// template has something to render.
func sampleView() *View {
	const cover = "/demo/cover.jpg"
	const avatar = "/demo/avatar.jpg"
	v := &View{
		V: &V{
			ID: 1, UrlAlias: "demo", Name: "Alex Rivera", Occupation: "Creative Director", Company: "Northwind Studio",
			FirstName: "Alex", LastName: "Rivera", Email: "alex@northwind.studio", Phone: "555 0100", RegionCode: "1",
			AlternativeEmail: "hello@northwind.studio", AlternativePhone: "555 0199", AlternativeRegionCode: "1",
			Location: "New York, USA", LocationUrl: "https://maps.example.com/?q=new+york", Dob: "12 March 1990",
			Description:    "<p>I design brands and digital products that people remember. Ten years leading creative teams for startups and global names.</p>",
			LanguageEnable: 1, DefaultLangISO: "en", DefaultLangName: "English", HasContactData: true,
			CoverType: 0, CoverUrl: cover, ProfileUrl: avatar, IsVerified: 1, ShowQrCode: 1, EnableDownloadQrCode: 1,
			EnableEnquiryForm: 1, Branding: 0, PrimaryColor: "#6366f1", BackgroundColor: "#ffffff", TextColor: "#111827",
			SocialLink: &SocialLink{Facebook: "facebook.com/alex", Twitter: "x.com/alex", Instagram: "instagram.com/alex",
				LinkedIn: "linkedin.com/in/alex", Youtube: "youtube.com/@alex", WhatsApp: "15550100", Pinterest: "pinterest.com/alex",
				Website: "northwind.studio"},
		},
		MSExists:  true,
		MS:        Sections{Header: "1", ContactList: "1", Services: "1", Products: "1", Galleries: "1", Blogs: "1", Map: "1", Testimonials: "1", BusinessHours: "1", Appointments: "1"},
		Languages: []Lang{{IsoCode: "en", Name: "English"}, {IsoCode: "fr", Name: "Fran\u00e7ais"}, {IsoCode: "ar", Name: "\u0627\u0644\u0639\u0631\u0628\u064a\u0629"}},
		TodayWeek: "tue",
		CardURL:   "/demo", CardURLFull: "https://cards.example.com/demo", ProductURL: "/products/1/demo", UserCurrencyIcon: "$",
		R:            Routes{AddContact: "/demo/vcf"},
		Animations:   ANIMATIONS,
		CustomQR:     CustomQR{Style: "square"},
		Dynamic:      &Dynamic{PrimaryColor: "#358ef4"},
		Appt:         &ApptDetail{},
		BlogSingle:   &Blog{ID: 1, Title: "Designing with intent", Description: "Notes on craft."},
		Banner:       &Banner{URL: "https://example.com/work", Title: "Featured project", Description: "See how we reimagined the Acme brand for 2026.", BannerButton: "View case study"},
		CustomLinks:  []CustomLink{{LinkName: "Book a 1:1 call", Link: "cal.com/alex", OpenNewTab: 1}, {LinkName: "Download my portfolio", Link: "northwind.studio/portfolio.pdf", ButtonColor: "#ef4444", OpenNewTab: 1}},
		PaymentLinks: []PaymentLink{{Label: "Pay with PayPal", LinkURL: "https://paypal.me/alex", DisplayType: 1}},
		Feat:         Features{SEO: true, CustomFonts: true, SocialLinks: true, Blog: true, Testimonials: true, Products: true, Gallery: true, Services: true, Appointments: true, Iframes: true},
	}
	v.BDT = []BDTRow{{1, "mon", "09:00 - 17:00"}, {2, "tue", "09:00 - 17:00"}, {3, "wed", "09:00 - 17:00"}, {4, "thu", "09:00 - 17:00"}, {5, "fri", "09:00 - 15:00"}, {6, "sat", ""}, {7, "sun", ""}}
	v.V.Services = []Service{
		{ID: 1, Name: "Brand identity", Description: "Logos, systems and guidelines that scale with your company."},
		{ID: 2, Name: "Product design", Description: "From first sketch to shipped interface, end to end."},
		{ID: 3, Name: "Creative direction", Description: "Campaign concepts and art direction for launches."}}
	cur := &Currency{CurrencyCode: "USD", CurrencyIcon: "$"}
	v.V.Products = []Product{
		{ID: 1, Name: "Brand starter kit", Description: "Logo, palette, type and a one-page guide.", Price: 490, CoverUrl: "/demo/p1.jpg", Currency: cur},
		{ID: 2, Name: "Website design sprint", Description: "Five days from brief to clickable prototype.", Price: 2400, CoverUrl: "/demo/p2.jpg", Currency: cur, ProductUrl: "https://example.com/sprint"},
		{ID: 3, Name: "Pitch deck polish", Description: "Story, layout and visuals for investor decks.", Price: 780, CoverUrl: "/demo/p3.jpg", Currency: cur}}
	for i := 1; i <= 6; i++ {
		v.V.Gallery = append(v.V.Gallery, GalleryFile{GalleryImage: fmt.Sprintf("/demo/g%d.jpg", i), Type: 0, Ext: "jpg"})
	}
	v.V.Testimonials = []Testimonial{
		{Name: "Sam Lee", Description: "Alex rebuilt our brand in three weeks and the results beat every expectation.", ImageUrl: "/demo/t1.jpg"},
		{Name: "Priya Nair", Description: "Rare mix of taste and rigour. Our launch has never looked this good.", ImageUrl: "/demo/t2.jpg"}}
	v.V.Blogs = []Blog{
		{ID: 1, Title: "Designing with intent", ShortDesc: "Notes on craft, constraints and shipping faster.", BlogIcon: "/demo/g4.jpg", CreatedAt: "12 Jan 2026", BlogURL: "/blog/1"},
		{ID: 2, Title: "What a brand system really is", ShortDesc: "Beyond the logo: tokens, voice and rules.", BlogIcon: "/demo/g2.jpg", CreatedAt: "3 Feb 2026", BlogURL: "/blog/2"}}
	v.V.LocationEmbedTag = "<iframe src=\"about:blank\" title=\"map\"></iframe>"
	v.V.GroupedGallery = []GalleryGroup{{Category: "Work", Items: v.V.Gallery}}
	return v
}

// TestRenderEveryTemplate renders all page templates (cards, legacy cards,
// vcard11 sub-pages, product pages) and fails on any execution error or
// leftover Blade syntax. Set VCARDS_DUMP=/some/dir to also write the HTML.
func TestRenderEveryTemplate(t *testing.T) {
	reg, err := NewRegistry()
	if err != nil {
		t.Fatalf("registry: %v", err)
	}
	dump := os.Getenv("VCARDS_DUMP")
	if dump != "" {
		_ = os.MkdirAll(dump, 0o755)
	}
	names := reg.Names()
	if len(names) < 150 {
		t.Fatalf("expected >=150 pages, got %d", len(names))
	}
	for _, key := range names {
		kind := key[:strings.IndexByte(key, '/')]
		name := key[strings.IndexByte(key, '/')+1:]
		var sb strings.Builder
		if err := reg.Execute(&sb, "en", kind, name, sampleView()); err != nil {
			t.Errorf("render %s: %v", key, err)
			continue
		}
		out := sb.String()
		// Go renders the password lock page itself before any template runs, so
		// the shared JS must never be told a password is set: the string
		// "false" is truthy in JS and left every card blurred behind a modal.
		// a missing doctype puts the page in quirks mode and breaks its layout
		// (vcard1 shipped without one and its images ballooned)
		if strings.HasPrefix(key, "vcard/") || strings.HasPrefix(key, "oldvcard/") || key == "vcard11/index" ||
			strings.HasPrefix(key, "products/") || strings.HasPrefix(key, "oldproducts/") {
			if !strings.HasPrefix(strings.ToLower(strings.TrimSpace(out)), "<!doctype html") {
				t.Errorf("%s: page does not start with <!DOCTYPE html>", key)
			}
		}
		if m := jsPasswordFlag.FindString(out); m != "" {
			t.Errorf("%s: JS password flag must be empty, found %q", key, m)
		}
		if m := bladeLeftover.FindString(out); m != "" {
			t.Errorf("%s: unrendered Blade syntax in output: %q", key, m)
		}
		if dump != "" {
			_ = os.WriteFile(filepath.Join(dump, strings.ReplaceAll(key, "/", "__")+".html"), []byte(out), 0o644)
		}
	}
}
