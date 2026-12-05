package database

import (
	"log"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"github.com/mrmhthegreat/vcards-go/internal/cardview"
	"github.com/mrmhthegreat/vcards-go/internal/models"
)

// Seed fills a fresh database with the same baseline data the original
// Laravel installers seed: super admin, demo user + tenant, currencies,
// plans with features, templates, payment gateways, site settings, CMS
// content and a fully populated demo vCard.
func Seed(db *gorm.DB) error {
	var userCount int64
	db.Model(&models.User{}).Count(&userCount)
	if userCount > 0 {
		log.Println("database already seeded, skipping")
		return nil
	}
	log.Println("seeding database ...")

	if err := seedCurrencies(db); err != nil {
		return err
	}
	if err := seedSettings(db); err != nil {
		return err
	}
	if err := seedTemplates(db); err != nil {
		return err
	}
	if err := seedPlans(db); err != nil {
		return err
	}
	if err := seedGateways(db); err != nil {
		return err
	}
	if err := seedCMS(db); err != nil {
		return err
	}
	if err := seedUsers(db); err != nil {
		return err
	}
	if err := seedDemoVcard(db); err != nil {
		return err
	}
	if err := seedFeatures(db); err != nil {
		return err
	}
	log.Println("seeding complete")
	return nil
}

// seedFeatures seeds the v14 extension features: NFC card products,
// WhatsApp store templates and a demo store + appointment windows so every
// feature is testable right after boot.
func seedFeatures(db *gorm.DB) error {
	// NFC products (original nfcs table)
	nfcs := []models.Nfc{
		{Name: "Classic NFC card", Description: "Matte PVC card with embedded NTAG chip. Tap to open your vCard.", Price: 25, IsActive: true},
		{Name: "Premium metal card", Description: "Brushed stainless steel NFC business card, engraved name.", Price: 49, IsActive: true},
		{Name: "NFC standee", Description: "Desk standee with tap-to-view chip for reception counters.", Price: 35, IsActive: true},
	}
	for i := range nfcs {
		if err := db.Where(models.Nfc{Name: nfcs[i].Name}).FirstOrCreate(&nfcs[i]).Error; err != nil {
			return err
		}
	}

	// WhatsApp store templates (original wp_store_templates)
	tplNames := []string{"Classic", "Grocery", "Restaurant", "Cloth Store", "Home Decor"}
	for _, name := range tplNames {
		tpl := models.StoreTemplate{Name: name, IsActive: true}
		if err := db.Where(models.StoreTemplate{Name: name}).FirstOrCreate(&tpl).Error; err != nil {
			return err
		}
	}

	// demo WhatsApp store with categories + products for the demo tenant
	var demo models.User
	if err := db.Where("email = ?", "demo@vcards.test").First(&demo).Error; err != nil {
		return nil // demo user missing: skip store seed
	}
	var storeCount int64
	db.Model(&models.WhatsAppStore{}).Where("tenant_id = ?", demo.TenantID).Count(&storeCount)
	if storeCount == 0 {
		store := models.WhatsAppStore{
			URLAlias: "demo-store", StoreName: "Rivera Design Shop",
			RegionCode: "+1", WhatsAppNo: "15551234567", TemplateID: 1,
			TenantID:    demo.TenantID,
			Description: "Prints, templates and design goods — order straight on WhatsApp.",
			Status:      true,
		}
		if err := db.Create(&store).Error; err != nil {
			return err
		}
		catPrints := models.StoreCategory{StoreID: store.ID, Name: "Art prints"}
		catGoods := models.StoreCategory{StoreID: store.ID, Name: "Studio goods"}
		if err := db.Create(&catPrints).Error; err != nil {
			return err
		}
		if err := db.Create(&catGoods).Error; err != nil {
			return err
		}
		products := []models.StoreProduct{
			{WhatsAppStoreID: store.ID, Name: "Sunset poster A3", Description: "Giclee print on 250gsm matte paper.", CategoryID: catPrints.ID, NetPrice: 8, SellingPrice: 19, IsAvailable: true},
			{WhatsAppStoreID: store.ID, Name: "City grid print A2", Description: "Minimal city map poster, unframed.", CategoryID: catPrints.ID, NetPrice: 12, SellingPrice: 29, IsAvailable: true},
			{WhatsAppStoreID: store.ID, Name: "Studio notebook", Description: "A5 dotted notebook with elastic band.", CategoryID: catGoods.ID, NetPrice: 4, SellingPrice: 12, IsAvailable: true},
			{WhatsAppStoreID: store.ID, Name: "Brand starter kit", Description: "Logo worksheet + color palette template.", CategoryID: catGoods.ID, NetPrice: 15, SellingPrice: 39, IsAvailable: false},
		}
		for i := range products {
			if err := db.Create(&products[i]).Error; err != nil {
				return err
			}
		}
	}

	// appointment windows for the demo card (Mon-Fri 9-17)
	var vcard models.Vcard
	if err := db.Where("url_alias = ?", "demo").First(&vcard).Error; err == nil {
		var aptCount int64
		db.Model(&models.Appointment{}).Where("vcard_id = ?", vcard.ID).Count(&aptCount)
		if aptCount == 0 {
			for d := 1; d <= 5; d++ {
				if err := db.Create(&models.Appointment{VcardID: vcard.ID, DayOfWeek: d, StartTime: "09:00", EndTime: "17:00"}).Error; err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func hash(pw string) string {
	b, _ := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.DefaultCost)
	return string(b)
}

func seedCurrencies(db *gorm.DB) error {
	currs := []models.Currency{
		{CurrencyName: "US Dollar", CurrencyIcon: "$", CurrencyCode: "USD"},
		{CurrencyName: "Euro", CurrencyIcon: "€", CurrencyCode: "EUR"},
		{CurrencyName: "British Pound", CurrencyIcon: "£", CurrencyCode: "GBP"},
		{CurrencyName: "Indian Rupee", CurrencyIcon: "₹", CurrencyCode: "INR"},
	}
	for i := range currs {
		if err := db.FirstOrCreate(&currs[i], models.Currency{CurrencyCode: currs[i].CurrencyCode}).Error; err != nil {
			return err
		}
	}
	return nil
}

func seedSettings(db *gorm.DB) error {
	settings := []models.Setting{
		{Key: "app_name", Value: "vCards"},
		{Key: "footer_text", Value: "Share your business card the modern way."},
		{Key: "currency", Value: "USD"},
		{Key: "allow_registration", Value: "1"},
		{Key: "brand_color", Value: "#6366f1"},
		{Key: "facebook_url", Value: "https://facebook.com"},
		{Key: "twitter_url", Value: "https://twitter.com"},
		{Key: "instagram_url", Value: "https://instagram.com"},
		{Key: "linkedin_url", Value: "https://linkedin.com"},
		{Key: "stripe_enabled", Value: "1"},
		{Key: "razorpay_enabled", Value: "1"},
		{Key: "manual_enabled", Value: "1"},
		// affiliate program (original settings keys)
		{Key: "enable_affiliation", Value: "1"},
		{Key: "affiliation_amount", Value: "10"},
		{Key: "affiliation_amount_type", Value: "percentage"},
		// extra payment gateways (all on; sandbox until keys are set)
		{Key: "paypal_enabled", Value: "1"},
		{Key: "paystack_enabled", Value: "1"},
		{Key: "flutterwave_enabled", Value: "1"},
		{Key: "phonepe_enabled", Value: "1"},
		{Key: "sslcommerz_enabled", Value: "1"},
		{Key: "iyzico_enabled", Value: "1"},
		{Key: "mercadopago_enabled", Value: "1"},
		{Key: "payfast_enabled", Value: "1"},
	}
	for i := range settings {
		if err := db.FirstOrCreate(&settings[i], models.Setting{Key: settings[i].Key}).Error; err != nil {
			return err
		}
	}
	return nil
}

func seedTemplates(db *gorm.DB) error {
	// 1:1 port of the original TemplatesSeeder: vcard1..38, oldVcard12..37
	// (IDs 39-64) and vcard39..42 (IDs 65-68). Preview images live under
	// public/assets/img exactly like the original paths.
	var count int64
	db.Model(&models.Template{}).Count(&count)
	if count >= int64(len(cardview.CARD_TEMPLATES)) {
		// Databases seeded by older releases stored preview paths that 404
		// for vcard12..37; repair them in place (no-op when already correct).
		for _, ct := range cardview.CARD_TEMPLATES {
			if err := db.Model(&models.Template{}).
				Where("name = ? AND path <> ?", ct.Name, ct.Path).
				Update("path", ct.Path).Error; err != nil {
				return err
			}
		}
		return nil
	}
	for i, ct := range cardview.CARD_TEMPLATES {
		tpl := models.Template{
			Name:     ct.Name,
			Path:     ct.Path,
			IsActive: true,
		}
		if err := db.Where(models.Template{Name: ct.Name}).
			FirstOrCreate(&tpl).Error; err != nil {
			return err
		}
		_ = i
	}
	return nil
}

func seedPlans(db *gorm.DB) error {
	var usd models.Currency
	if err := db.Where("currency_code = ?", "USD").First(&usd).Error; err != nil {
		return err
	}
	plans := []struct {
		models.Plan
		feature models.PlanFeature
	}{
		{
			Plan: models.Plan{
				Name: "Free", NoOfVCards: 1, CurrencyID: usd.ID, Price: 0,
				Frequency: models.PlanMonthly, IsDefault: 1, TrialDays: 0,
				Description: "Everything you need to try vCards",
				IsActive:    true,
			},
			feature: models.PlanFeature{
				ProductsServices: true, Testimonials: true, SocialLinks: true,
				EnquiryForm: true, Gallery: true,
			},
		},
		{
			Plan: models.Plan{
				Name: "Pro", NoOfVCards: 10, CurrencyID: usd.ID, Price: 9.99,
				Frequency: models.PlanMonthly, TrialDays: 7,
				Description: "For professionals who want it all",
				IsActive:    true,
			},
			feature: models.PlanFeature{
				ProductsServices: true, Testimonials: true, HideBranding: true,
				EnquiryForm: true, SocialLinks: true, PasswordProtect: true,
				CustomCSS: true, CustomJS: true, CustomFonts: true,
				Gallery: true, Analytics: true, Blog: true, SEO: true,
				Appointments: true, WhatsAppStore: true, Affiliation: true,
			},
		},
		{
			Plan: models.Plan{
				Name: "Enterprise", NoOfVCards: models.UnlimitedVCards, CurrencyID: usd.ID, Price: 99.99,
				Frequency: models.PlanYearly, TrialDays: 14,
				Description: "Unlimited cards and priority support for teams",
				IsActive:    true,
			},
			feature: models.PlanFeature{
				ProductsServices: true, Testimonials: true, HideBranding: true,
				EnquiryForm: true, SocialLinks: true, PasswordProtect: true,
				CustomCSS: true, CustomJS: true, CustomFonts: true,
				Gallery: true, Appointments: true, Analytics: true, Blog: true, SEO: true,
				WhatsAppStore: true, Affiliation: true,
			},
		},
	}
	for i := range plans {
		p := &plans[i].Plan
		if err := db.Where("name = ?", p.Name).FirstOrCreate(p).Error; err != nil {
			return err
		}
		plans[i].feature.PlanID = p.ID
		var existing models.PlanFeature
		if err := db.Where("plan_id = ?", p.ID).First(&existing).Error; err != nil {
			if err := db.Create(&plans[i].feature).Error; err != nil {
				return err
			}
		}
	}
	return nil
}

func seedGateways(db *gorm.DB) error {
	gateways := []models.PaymentGatewayModel{
		{Slug: "stripe", Name: "Stripe", IsActive: true, TestMode: true},
		{Slug: "razorpay", Name: "Razorpay", IsActive: true, TestMode: true},
		{Slug: "manual", Name: "Bank transfer / Manual", IsActive: true, TestMode: true},
	}
	for i := range gateways {
		if err := db.Where("slug = ?", gateways[i].Slug).FirstOrCreate(&gateways[i]).Error; err != nil {
			return err
		}
	}
	return nil
}

func seedCMS(db *gorm.DB) error {
	sliders := []models.FrontSlider{
		{Title: "Your business card, reinvented for the digital age", SubTitle: "Create a beautiful digital business card in minutes. Share it with anyone via a link, QR code, or NFC — no app required.", BtnText: "Create your card", BtnLink: "/register", IsActive: true},
		{Title: "One card. Every network. Zero printing costs.", SubTitle: "Update your details anytime — every share stays up to date automatically.", BtnText: "See pricing", BtnLink: "/pricing", IsActive: true},
	}
	features := []models.FrontFeature{
		{Title: "Digital vCards", Description: "Design smart business cards with services, products, galleries and testimonials.", Icon: "card", IsActive: true},
		{Title: "QR code & sharing", Description: "Every card ships with an auto-generated QR code, vCard download and share button.", Icon: "qr", IsActive: true},
		{Title: "Appointments", Description: "Let visitors book time slots through your card's business hours.", Icon: "clock", IsActive: true},
		{Title: "Analytics", Description: "Track views, devices, browsers and daily traffic for every card.", Icon: "chart", IsActive: true},
		{Title: "Enquiries inbox", Description: "Receive contact form submissions directly in your dashboard.", Icon: "inbox", IsActive: true},
		{Title: "Multi-language", Description: "The platform ships with multiple languages, switchable per user and per card.", Icon: "globe", IsActive: true},
	}
	faqs := []models.FrontFAQ{
		{Question: "What is a digital business card?", Answer: "A digital business card (vCard) is a shareable web page with your contact details, services, portfolio and more. Anyone can open it from a link or QR code — no app needed.", IsActive: true},
		{Question: "Can I try it for free?", Answer: "Yes. The Free plan gives you one fully functional card. Upgrade to Pro or Enterprise whenever you need more.", IsActive: true},
		{Question: "Can I download my card as a contact file?", Answer: "Every public card has a \"Save contact\" button that downloads a standard .vcf (vCard) file — compatible with iOS, Android and desktop contacts apps.", IsActive: true},
		{Question: "Which payment methods are supported?", Answer: "Stripe and Razorpay are integrated out of the box, plus manual/offline payments approved by the admin.", IsActive: true},
	}
	testimonials := []models.FrontTestimonial{
		{Name: "Sarah Mitchell", Position: "Real Estate Agent", Description: "My clients just scan the QR code and everything is saved. I update my listings weekly and the card never goes out of date.", IsActive: true},
		{Name: "David Okafor", Position: "Startup Founder", Description: "We swapped paper cards for vCards at our whole company. The analytics tell us which events actually bring leads.", IsActive: true},
		{Name: "Ana Ruiz", Position: "Freelance Designer", Description: "The gallery and products sections turned my card into a mini portfolio. It pays for itself.", IsActive: true},
	}
	blogs := []models.Blog{
		{Title: "5 reasons to ditch paper business cards in 2026", Slug: "5-reasons-to-ditch-paper-business-cards", Description: "Paper cards get lost, cost a fortune to print, and cannot be updated. Digital business cards solve all three problems — here is how to make the switch painless.", IsActive: true},
		{Title: "How to network smarter with a QR code business card", Slug: "qr-code-business-card-guide", Description: "A QR code turns a 30-second conversation into a saved contact. Learn the best places to display yours and what to put above the fold of your card.", IsActive: true},
		{Title: "Getting started with vCards in 10 minutes", Slug: "getting-started-with-vcards", Description: "From signup to a shareable card: a quick walkthrough of templates, sections, colours and sharing.", IsActive: true},
	}
	pages := []models.CustomPage{
		{Title: "Privacy Policy", Slug: "privacy-policy", Content: "We respect your privacy. vCards stores only the information you enter in your cards and dashboard, and never sells your data to third parties. Uploaded images are stored on our servers solely to display your cards. You may delete your account and all associated data at any time from your dashboard.", IsActive: true},
		{Title: "Terms & Conditions", Slug: "terms-conditions", Content: "By creating an account you agree to use vCards lawfully, to not upload illegal or copyrighted content, and to keep your credentials secure. Paid subscriptions renew per the billing period chosen at checkout and can be cancelled at any time from the subscription page.", IsActive: true},
		{Title: "About us", Slug: "about", Content: "vCards is the modern way to share who you are. We help professionals, teams and creators replace paper business cards with smart, always-up-to-date digital cards that anyone can open with a single link or scan.", IsActive: true},
	}
	for _, s := range sliders {
		if err := db.FirstOrCreate(&s, models.FrontSlider{Title: s.Title}).Error; err != nil {
			return err
		}
	}
	for _, f := range features {
		if err := db.FirstOrCreate(&f, models.FrontFeature{Title: f.Title}).Error; err != nil {
			return err
		}
	}
	for _, f := range faqs {
		if err := db.FirstOrCreate(&f, models.FrontFAQ{Question: f.Question}).Error; err != nil {
			return err
		}
	}
	for _, t := range testimonials {
		if err := db.FirstOrCreate(&t, models.FrontTestimonial{Name: t.Name}).Error; err != nil {
			return err
		}
	}
	for _, b := range blogs {
		if err := db.FirstOrCreate(&b, models.Blog{Slug: b.Slug}).Error; err != nil {
			return err
		}
	}
	for _, p := range pages {
		if err := db.FirstOrCreate(&p, models.CustomPage{Slug: p.Slug}).Error; err != nil {
			return err
		}
	}
	return nil
}

func seedUsers(db *gorm.DB) error {
	// super admin (DefaultUserSeeder equivalent)
	admin := models.User{
		FirstName: "Super", LastName: "Admin",
		Email: "admin@vcards.test", Password: hash("Admin@1234"),
		Role: models.RoleSuperAdmin, IsActive: true, Language: "en",
		EmailVerifiedAt: ptrTime(time.Now()),
	}
	if err := db.Where("email = ?", admin.Email).FirstOrCreate(&admin).Error; err != nil {
		return err
	}

	// demo tenant + user with a default Free subscription
	tenant := models.Tenant{Company: "Demo Studio", Username: "demostudio"}
	if err := db.Where("username = ?", tenant.Username).FirstOrCreate(&tenant).Error; err != nil {
		return err
	}
	demo := models.User{
		FirstName: "Demo", LastName: "User",
		Email: "demo@vcards.test", Password: hash("Demo@1234"),
		Role: models.RoleUser, IsActive: true, Language: "en",
		EmailVerifiedAt: ptrTime(time.Now()), TenantID: tenant.ID,
	}
	if err := db.Where("email = ?", demo.Email).FirstOrCreate(&demo).Error; err != nil {
		return err
	}

	// the demo account runs on Pro so every feature is visible out of the box
	var proPlan models.Plan
	if err := db.Where("name = ?", "Pro").First(&proPlan).Error; err != nil {
		return err
	}
	sub := models.Subscription{
		TenantID: tenant.ID, PlanID: proPlan.ID, PlanAmount: proPlan.Price,
		PlanFrequency: proPlan.Frequency, NoOfVCards: proPlan.NoOfVCards,
		StartsAt: time.Now(), EndsAt: time.Now().AddDate(100, 0, 0), Status: true,
	}
	var count int64
	db.Model(&models.Subscription{}).Where("tenant_id = ?", tenant.ID).Count(&count)
	if count == 0 {
		if err := db.Create(&sub).Error; err != nil {
			return err
		}
	}
	return nil
}

func seedDemoVcard(db *gorm.DB) error {
	var demo models.User
	if err := db.Where("email = ?", "demo@vcards.test").First(&demo).Error; err != nil {
		return err
	}
	var count int64
	db.Model(&models.Vcard{}).Where("tenant_id = ?", demo.TenantID).Count(&count)
	if count > 0 {
		return nil
	}

	var tpl models.Template
	db.Where("name = ?", "vcard1").First(&tpl)

	vcard := models.Vcard{
		TenantID:   demo.TenantID,
		URLAlias:   "demo",
		Name:       "Alex Rivera",
		Occupation: "Creative Director",
		FirstName:  "Alex", LastName: "Rivera",
		Email:        "alex@rivera.design",
		Phone:        "+1 555 010 2233",
		Location:     "New York, USA",
		Company:      "Rivera Design Co.",
		JobTitle:     "Design Consultant",
		Description:  "I help brands tell their story through design. Over the last decade I have led creative direction for startups and Fortune 500 companies alike. Reach out and let's make something great.",
		ProfileURL:   "https://i.pravatar.cc/300?img=13",
		CoverURL:     "https://picsum.photos/seed/vcardscover/1200/500",
		TemplateID:   tpl.ID,
		PrimaryColor: "#6366f1", BackgroundColor: "#ffffff", TextColor: "#111827",
		Branding: true, Status: true, ShareBtn: true,
		LanguageEnable: 1, WeekFormat: 1,
		EnableContact: 1, EnableEnquiryForm: 1, EnableDownloadQrCode: 1,
		ShowProductEnquiryBtn: 1, ShowServiceEnquiryBtn: 1, ShowQrCode: 1,
		QrCodeDownloadSize: 130, WhatsappShare: 1,
	}
	if err := db.Create(&vcard).Error; err != nil {
		return err
	}

	// vcard_sections row: every section visible (like a fresh card in
	// the original, where no row means all sections show)
	section := models.VcardSection{
		VcardID: vcard.ID, Header: "1", ContactList: "1", Services: "1",
		Products: "1", Galleries: "1", Blogs: "1", Map: "1",
		Testimonials: "1", BusinessHours: "1", Appointments: "1",
	}
	if err := db.Create(&section).Error; err != nil {
		return err
	}
	banner := models.Banner{
		VcardID: vcard.ID, URL: "https://example.com/work",
		Title:        "Featured Project",
		Description:  "See how we reimagined the Acme brand for 2026.",
		BannerButton: "View case study",
	}
	if err := db.Create(&banner).Error; err != nil {
		return err
	}
	apptDetail := models.AppointmentDetail{VcardID: vcard.ID, IsPaid: 0}
	if err := db.Create(&apptDetail).Error; err != nil {
		return err
	}
	payLink := models.VcardPaymentLink{
		VcardID: vcard.ID, Label: "Buy me a coffee",
		Description: "9xx9xx@upi", DisplayType: 2,
	}
	if err := db.Create(&payLink).Error; err != nil {
		return err
	}

	services := []models.VcardService{
		{Name: "Brand Identity", Description: "Logos, color systems and complete visual identities that make your brand unforgettable.", ServiceURL: "https://example.com/branding", Icon: "https://img.icons8.com/fluency/96/branding.png", Amount: 1200},
		{Name: "Web Design", Description: "Conversion-focused marketing sites and product UI that look stunning on every device.", ServiceURL: "https://example.com/web", Icon: "https://img.icons8.com/fluency/96/domain.png", Amount: 2500},
		{Name: "Art Direction", Description: "Campaign concepting, photography direction and consistent creative across channels.", ServiceURL: "https://example.com/art", Icon: "https://img.icons8.com/fluency/96/art-and-design.png", Amount: 800},
	}
	for i := range services {
		services[i].VcardID = vcard.ID
		if err := db.Create(&services[i]).Error; err != nil {
			return err
		}
	}
	products := []models.Product{
		{Name: "Brand Sprint (2 weeks)", Price: "2500", Description: "A two-week engagement to define your positioning, logo and visual language.", IsAvailable: true, ImageURL: "https://picsum.photos/seed/prod1/600/400", CurrencyID: 1},
		{Name: "Landing Page Design", Price: "990", Description: "A high-converting landing page designed and delivered in five days.", IsAvailable: true, ImageURL: "https://picsum.photos/seed/prod2/600/400", CurrencyID: 1},
	}
	for i := range products {
		products[i].VcardID = vcard.ID
		if err := db.Create(&products[i]).Error; err != nil {
			return err
		}
	}
	testimonials := []models.Testimonial{
		{Name: "Maya Chen", Description: "Alex rebuilt our identity in three weeks and our conversion rate doubled.", Rating: 5, ImageURL: "https://i.pravatar.cc/150?img=45"},
		{Name: "Tom Bradley", Description: "The most professional designer we have worked with. Communication was flawless.", Rating: 5, ImageURL: "https://i.pravatar.cc/150?img=12"},
	}
	for i := range testimonials {
		testimonials[i].VcardID = vcard.ID
		if err := db.Create(&testimonials[i]).Error; err != nil {
			return err
		}
	}
	social := models.SocialLink{
		VcardID: vcard.ID, Website: "https://rivera.design", Facebook: "https://facebook.com",
		Twitter: "https://twitter.com", Instagram: "https://instagram.com",
		LinkedIn: "https://linkedin.com", Youtube: "https://youtube.com",
		WhatsApp: "https://wa.me/15550102233",
	}
	if err := db.Create(&social).Error; err != nil {
		return err
	}
	hours := []models.BusinessHour{
		{VcardID: vcard.ID, DayOfWeek: 1, StartTime: "09:00", EndTime: "17:00"},
		{VcardID: vcard.ID, DayOfWeek: 2, StartTime: "09:00", EndTime: "17:00"},
		{VcardID: vcard.ID, DayOfWeek: 3, StartTime: "09:00", EndTime: "17:00"},
		{VcardID: vcard.ID, DayOfWeek: 4, StartTime: "09:00", EndTime: "17:00"},
		{VcardID: vcard.ID, DayOfWeek: 5, StartTime: "09:00", EndTime: "15:00"},
	}
	for i := range hours {
		if err := db.Create(&hours[i]).Error; err != nil {
			return err
		}
	}
	links := []models.CustomLink{
		{VcardID: vcard.ID, Title: "Portfolio", URL: "https://example.com/portfolio", ShowAsButton: true},
		{VcardID: vcard.ID, Title: "Book a call", URL: "https://example.com/booking", ShowAsButton: true},
	}
	for i := range links {
		if err := db.Create(&links[i]).Error; err != nil {
			return err
		}
	}
	cardBlogs := []models.VcardBlog{
		{VcardID: vcard.ID, Title: "Design systems that scale", Description: "How small teams build design systems that keep up with product velocity without a design department.", Icon: "https://img.icons8.com/fluency/48/open-book.png"},
		{VcardID: vcard.ID, Title: "The 2026 brand refresh playbook", Description: "A step-by-step process for refreshing a tired brand without losing recognition.", Icon: "https://img.icons8.com/fluency/48/open-book.png"},
	}
	for i := range cardBlogs {
		if err := db.Create(&cardBlogs[i]).Error; err != nil {
			return err
		}
	}
	gallery := []models.GalleryImage{
		{VcardID: vcard.ID, Type: "image", ImageURL: "https://picsum.photos/seed/vc1/600/400"},
		{VcardID: vcard.ID, Type: "image", ImageURL: "https://picsum.photos/seed/vc2/600/400"},
		{VcardID: vcard.ID, Type: "image", ImageURL: "https://picsum.photos/seed/vc3/600/400"},
	}
	for i := range gallery {
		if err := db.Create(&gallery[i]).Error; err != nil {
			return err
		}
	}

	// showcase aliases: the same card rendered through other template
	// families so every design can be inspected out of the box
	showcases := []struct{ Tpl, Alias string }{
		{"vcard11", "portfolio-demo"}, {"vcard22", "demo-v22"},
		{"oldVcard12", "demo-old12"}, {"vcard34", "demo-v34"},
	}
	for _, s := range showcases {
		var t models.Template
		if err := db.Where("name = ?", s.Tpl).First(&t).Error; err != nil {
			continue
		}
		clone := vcard
		clone.ID = 0
		clone.URLAlias = s.Alias
		clone.TemplateID = t.ID
		if err := db.Create(&clone).Error; err != nil {
			return err
		}
		cloneCardRelations(db, vcard.ID, clone.ID)
	}
	return nil
}

func ptrTime(t time.Time) *time.Time { return &t }

// cloneCardRelations copies every per-card section row from one card to
// another (used by the showcase seeds) using each table's real columns.
func cloneCardRelations(db *gorm.DB, from, to uint) {
	tables := []string{"vcard_services", "vcard_blogs", "testimonials", "galleries",
		"business_hours", "custom_links", "social_links", "products",
		"vcard_sections", "banners", "appointment_details", "vcard_payment_links"}
	for _, tbl := range tables {
		cols, err := db.Migrator().ColumnTypes(tbl)
		if err != nil {
			continue
		}
		var names []string
		for _, c := range cols {
			n := c.Name()
			if n == "id" || n == "vcard_id" {
				continue
			}
			names = append(names, n)
		}
		if len(names) == 0 {
			continue
		}
		colList := "`" + strings.Join(names, "`, `") + "`"
		q := "INSERT INTO `" + tbl + "` (`vcard_id`, " + colList + ") " +
			"SELECT ?, " + colList + " FROM `" + tbl + "` WHERE vcard_id = ?"
		if err := db.Exec(q, to, from).Error; err != nil {
			log.Printf("clone %s: %v", tbl, err)
		}
	}
}
