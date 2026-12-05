package cardview

import (
	"fmt"
	"html/template"
	"math"
	"net/url"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/mrmhthegreat/vcards-go/internal/models"
)

// Builder assembles the card View from the persisted models, mirroring
// VcardController::show() in the original (relation loading, URL precompute,
// business-hours week formatting, QR custom colours, social link HTML).
type Builder struct {
	// Card and relations (loaded by the handler).
	Card       *models.Vcard
	Owner      *models.User
	Sections   *models.VcardSection
	Banner     *models.Banner
	Iframes    []models.Iframe
	Dynamic    *models.DynamicVcard
	Appt       *models.AppointmentDetail
	Links      []models.VcardPaymentLink
	Custom     []models.CustomLink
	UserSets   []models.UserSetting
	QR         []models.QrcodeEdit
	Stores     []models.WhatsAppStore
	BlogSingle *models.VcardBlog
	Template   models.Template

	// request context
	Lang        string // active session language (iso)
	BaseURL     string // app base URL without trailing slash
	CardURLFull string // current page URL
	CSRF        string
	Auth        bool
	AuthUser    *models.User
	ReqPath     string // sub-page hint for vcard11 nav states

	// plan gating
	Features Features
	HasSub   bool
}

// Build produces the View for the template engine.
func (b *Builder) Build() *View {
	c := b.Card
	v := &View{}
	alias := c.URLAlias

	us := map[string]string{}
	for _, s := range b.UserSets {
		us[s.Key] = s.Value
	}

	// ---- V (card fields) -------------------------------------------------
	tv := &V{
		ID: c.ID, UrlAlias: alias, Name: c.Name, Occupation: c.Occupation,
		FirstName: c.FirstName, LastName: c.LastName,
		Email: c.Email, Phone: c.Phone,
		AlternativeEmail: c.AltEmail, AlternativePhone: c.AltPhone,
		AlternativeRegionCode: c.AltRegionCode, RegionCode: c.RegionCode,
		Location: c.Location, Company: c.Company, JobTitle: c.JobTitle,
		Dob: c.DOB, DobIcon: c.DobIcon, Description: c.Description,
		TemplateID: c.TemplateID, Status: c.Status, Password: c.Password,
		Branding: b01(c.Branding), FontFamily: c.FontFamily, FontSize: c.FontSize,
		CustomCss: c.CustomCSS, CustomJs: c.CustomJS,
		CoverType: c.CoverType, CoverImageType: c.CoverImageType,
		CoverUrl: c.CoverURL, ProfileUrl: c.ProfileURL, YoutubeLink: c.YoutubeLink,
		LocationType: c.LocationType, LocationUrl: c.LocationURL,
		LocationEmbedTag: c.LocationEmbedTag,
		MetaDescription:  c.MetaDescription, MetaKeyword: c.MetaKeyword,
		SiteTitle: c.SiteTitle, HomeTitle: c.HomeTitle,
		DefaultLanguage: c.Language, DeaultLanguage: c.Language,
		LanguageEnable: c.LanguageEnable, WeekFormat: c.WeekFormat,
		IsVerified: c.IsVerified, MadeBy: c.MadeBy, MadeByUrl: c.MadeByUrl,
		GoogleAnalytics:       c.GoogleAnalytics,
		EnableAffiliation:     c.EnableAffiliation,
		EnableContact:         c.EnableContact,
		EnableDownloadQrCode:  c.EnableDownloadQrCode,
		EnableEnquiryForm:     c.EnableEnquiryForm,
		ShowProductEnquiryBtn: c.ShowProductEnquiryBtn,
		ShowServiceEnquiryBtn: c.ShowServiceEnquiryBtn,
		ShowQrCode:            c.ShowQrCode,
		QrCodeDownloadSize:    c.QrCodeDownloadSize,
		ServicesSliderView:    c.ServicesSliderView,
		HideStickybar:         c.HideStickybar,
		WhatsappShare:         c.WhatsappShare,
		PrivacyPolicy:         c.PrivacyPolicy,
		PrimaryColor:          c.PrimaryColor,
		BackgroundColor:       c.BackgroundColor,
		TextColor:             c.TextColor,
		TermCondition:         c.TermCondition,
		User:                  &Owner{ID: c.UserID, AffiliateCode: b.Owner.AffiliateCode, MadeBy: c.MadeBy},
		DefaultLangISO:        firstWord(c.Language, "en"),
		DefaultLangName:       langDisplayName(c.Language),
		HasContactData:        c.Email != "" || c.AltEmail != "" || c.Phone != "" || c.AltPhone != "" || c.DOB != "" || c.Location != "",
	}
	if b.Owner != nil {
		tv.User = &Owner{ID: b.Owner.ID, AffiliateCode: b.Owner.AffiliateCode, MadeBy: c.MadeBy}
	}

	// cover class (the @php $coverClass ternary, both original variants)
	if c.CoverImageType == 0 {
		tv2 := "object-fit-cover"
		_ = tv2
	}
	switch {
	case c.CoverImageType == 0:
		v.CoverClass = "object-fit-cover"
	default:
		v.CoverClass = "object-fit-contain"
	}

	// ---- relations -------------------------------------------------------
	for _, s := range c.Services {
		tv.Services = append(tv.Services, Service{
			ID: s.ID, Name: s.Name, Description: s.Description,
			ServiceIcon: s.Icon, ServiceUrl: s.ServiceURL, Amount: s.Amount,
		})
	}
	for _, bl := range c.Blogs {
		tv.Blogs = append(tv.Blogs, Blog{
			ID: bl.ID, Title: bl.Title, Description: bl.Description,
			BlogIcon: bl.Icon, CreatedAt: bl.CreatedAt.Format("2006-01-02"),
			BlogURL:    fmt.Sprintf("%s/%s/blog/%d", b.BaseURL, alias, bl.ID),
			ShortDesc:  limitRunes(bl.Description, 200, "...."),
			ShortTitle: limitRunes(bl.Title, 20, "..."),
		})
	}
	for i := len(tv.Blogs) - 1; i >= 0; i-- {
		tv.BlogsReversed = append(tv.BlogsReversed, tv.Blogs[i])
	}
	for _, t := range c.Testimonials {
		tv.Testimonials = append(tv.Testimonials, Testimonial{
			Name: t.Name, Description: t.Description, ImageUrl: t.ImageURL,
		})
	}
	for _, g := range c.GalleryImages {
		cat := ""
		if g.CategoryID > 0 {
			for _, gc := range c.GalleryCategories {
				if gc.ID == g.CategoryID {
					cat = gc.Name
				}
			}
		}
		tv.Gallery = append(tv.Gallery, GalleryFile{
			GalleryImage: g.ImageURL, Link: g.Link, Type: g.TypeInt(),
			CategoryName: cat, Ext: strings.ToLower(strings.TrimPrefix(path.Ext(g.ImageURL), ".")),
		})
	}
	// grouped gallery (category name -> items), original order preserved.
	seen := map[string]int{}
	for _, g := range tv.Gallery {
		if g.CategoryName == "" {
			continue
		}
		if i, ok := seen[g.CategoryName]; ok {
			tv.GroupedGallery[i].Items = append(tv.GroupedGallery[i].Items, g)
		} else {
			seen[g.CategoryName] = len(tv.GroupedGallery)
			tv.GroupedGallery = append(tv.GroupedGallery, GalleryGroup{Category: g.CategoryName, Items: []GalleryFile{g}})
		}
	}
	for _, h := range c.BusinessHours {
		row := BusinessHour{DayOfWeek: h.DayOfWeek, StartTime: h.StartTime, EndTime: h.EndTime}
		tv.BusinessHours = append(tv.BusinessHours, row)
		if h.EndTime != "00:00" {
			tv.AppointmentHours = append(tv.AppointmentHours, row)
		}
	}
	if c.SocialLink != nil {
		tv.SocialLink = &SocialLink{
			Facebook: c.SocialLink.Facebook, Twitter: c.SocialLink.Twitter,
			Instagram: c.SocialLink.Instagram, LinkedIn: c.SocialLink.LinkedIn,
			Youtube: c.SocialLink.Youtube, WhatsApp: c.SocialLink.WhatsApp,
			Pinterest: c.SocialLink.Pinterest, Reddit: c.SocialLink.Reddit,
			Tumblr: c.SocialLink.Tumblr, Website: c.SocialLink.Website,
			SocialLinks: c.SocialLink.ExtraLinks,
		}
	}
	for _, p := range c.Products {
		sym, code := "$", "USD"
		if p.CurrencyID > 0 {
			sym, code = currencyOf(strconv.Itoa(int(p.CurrencyID)))
		} else if cid := us["currency_id"]; cid != "" {
			sym, code = currencyOf(cid)
		}
		curr := &Currency{CurrencyCode: code, CurrencyIcon: sym, CurrencySymbol: sym}
		pv := Product{
			ID: p.ID, Name: p.Name, Description: p.Description,
			Price: p.PriceFloat(), ProductIcon: p.Icon, ProductUrl: p.ProductURL,
			CoverUrl: p.ImageURL, CurrencyId: p.CurrencyID,
			Currency:  curr,
			StoreName: p.StoreName, UrlAlias: alias,
		}
		if p.ImageURL != "" {
			pv.Media = append(pv.Media, Media{URL: p.ImageURL})
		}
		tv.Products = append(tv.Products, pv)
	}
	for _, l := range b.Links {
		pl := PaymentLink{Label: l.Label, Description: l.Description, DisplayType: l.DisplayType, IconURL: l.IconURL}
		switch l.DisplayType {
		case 2: // UPI
			d := strings.TrimSpace(l.Description)
			if strings.HasPrefix(strings.ToLower(d), "upi://") {
				pl.LinkURL = d
			} else {
				pl.LinkURL = "upi://pay?pa=" + url.QueryEscape(d) + "&cu=INR"
			}
		case 4: // image
			pl.LinkURL = l.Description
			if l.IconURL != "" {
				pl.LinkURL = l.IconURL
			}
			pl.IsImageType = true
		default: // link
			pl.LinkURL = l.Description
		}
		tv.PaymentLinks = append(tv.PaymentLinks, pl)
	}
	v.PaymentLinks = tv.PaymentLinks
	tv.Iframes = toIframes(b.Iframes)
	tv.InstagramEmbed = embedOf(c.InstagramEmbed)
	tv.LinkedinEmbed = embedOf(c.LinkedinEmbed)
	tv.DynamicVcard = toDynamic(b.Dynamic)
	tv.QRMediaURL = c.QRMediaURL

	if len(tv.Services) > 0 {
		v.LastService = &tv.Services[len(tv.Services)-1]
	}
	if b.HasSub {
		v.HasActiveSub = &SubInfo{Plan: &PlanInfo{PlanFeature: &PlanFeatures{
			Affiliation: b.Features.SocialLinks, EnquiryForm: true}}}
	}
	v.V = tv

	// ---- managesection ---------------------------------------------------
	if b.Sections != nil {
		v.MS = Sections{
			Header: b.Sections.Header, ContactList: b.Sections.ContactList,
			Services: b.Sections.Services, Products: b.Sections.Products,
			Galleries: b.Sections.Galleries, Blogs: b.Sections.Blogs,
			Map: b.Sections.Map, Testimonials: b.Sections.Testimonials,
			BusinessHours: b.Sections.BusinessHours, Appointments: b.Sections.Appointments,
			Iframe: b.Sections.Iframe, Banner: b.Sections.Banner,
			InstaEmbed: b.Sections.InstaEmbed, LinkedinEmbed: b.Sections.LinkedinEmbed,
			PaymentLink: b.Sections.PaymentLink, WhatsappStore: b.Sections.WhatsappStore,
			OneSignalNotification: b.Sections.OneSignalNotification,
			NewsLatterPopup:       b.Sections.NewsLatterPopup,
		}
		v.MSExists = true
	}

	// ---- singletons ------------------------------------------------------
	if b.Banner != nil {
		v.Banner = &Banner{URL: b.Banner.URL, Title: b.Banner.Title,
			Description: b.Banner.Description, BannerButton: b.Banner.BannerButton}
	}
	if b.Appt != nil {
		v.Appt = &ApptDetail{IsPaid: b.Appt.IsPaid, Price: b.Appt.Price}
	}
	if b.Dynamic != nil {
		v.Dynamic = tv.DynamicVcard
	} else {
		v.Dynamic = &Dynamic{PrimaryColor: "#358ef4"}
	}
	if b.BlogSingle != nil {
		v.BlogSingle = &Blog{
			ID: b.BlogSingle.ID, Title: b.BlogSingle.Title,
			Description: b.BlogSingle.Description, BlogIcon: b.BlogSingle.Icon,
			CreatedAt: b.BlogSingle.CreatedAt.Format("2006-01-02"),
			BlogURL:   fmt.Sprintf("%s/%s/blog/%d", b.BaseURL, alias, b.BlogSingle.ID),
		}
	}
	v.Iframes = tv.Iframes

	// ---- user settings ---------------------------------------------------
	enableAff, _ := strconv.Atoi(us["enable_affiliation"])
	if b.Card != nil && b.Card.EnableAffiliation > 0 {
		enableAff = b.Card.EnableAffiliation
	}
	v.UserSetting = UserSettings{
		StripeKey: us["stripe_key"], ManualPaymentGuide: us["manual_payment_guide"],
		WhatsappShare: us["whatsapp_share"], HideStickybar: us["hide_stickybar"],
		EnableAffiliation: enableAff,
	}
	v.StripeKey = us["stripe_key"]
	v.RazorpayKey = us["razorpay_key"]
	v.ManualPaymentGuide = us["manual_payment_guide"]
	for _, k := range []string{"stripe_enable", "paypal_enable", "flutterwave_enable",
		"paytack_enable", "phonepe_enable", "manually_payment", "rozorpay_enable",
		"mercado_pago_enable", "payfast_enable", "iyzico_enable", "cashfree_enable",
		"sslcommerz_enable"} {
		if us[k] == "1" || us[k] == "true" {
			v.GatewaysOn = true
		}
	}
	v.InquiryEnabled = b01s(us["enable_attachment_for_inquiry"])
	v.ContactRequestEnabled = b01s(us["ask_details_before_downloading_contact"])
	v.PWAEnabled = b01s(us["enable_pwa"])
	v.PWAIcon = "/logo.png"
	if p := us["pwa_icon"]; p != "" {
		v.PWAIcon = p
	}
	sym, code := "$", "USD"
	if cid := us["currency_id"]; cid != "" {
		sym, code = currencyOf(cid)
	}
	v.Currency = &Currency{CurrencyCode: code, CurrencyIcon: sym, CurrencySymbol: sym}
	v.UserCurrencyIcon = sym
	// payment methods offered on the card
	for _, k := range []string{"stripe_enable", "paypal_enable", "paytack_enable",
		"phonepe_enable", "manually_payment", "rozorpay_enable", "mercado_pago_enable",
		"payfast_enable", "sslcommerz_enable", "iyzico_enable", "cashfree_enable",
		"flutterwave_enable"} {
		if us[k] == "1" || us[k] == "true" {
			v.PaymentMethods = append(v.PaymentMethods, gatewayLabel(k))
		}
	}

	// ---- sections data ---------------------------------------------------
	v.BDT = buildBDT(c.BusinessHours, c.WeekFormat)
	v.TodayWeek = strings.ToLower(time.Now().Format("Mon"))
	v.Animations = ANIMATIONS

	// appointment options (translated labels)
	v.ApptOptionsAll = []Option{
		{"stripe", "Stripe"}, {"paypal", "Paypal"}, {"manually", "Manually"},
		{"phonepe", "PhonePe"}, {"paystack", "Paystack"}, {"razorpay", "Razorpay"},
		{"flutterwave", "Flutterwave"}, {"mercado_pago", "Mercado Pago"},
		{"payfast", "Payfast"}, {"sslcommerz", "Sslcommerz"},
		{"iyzico", "Iyzico"}, {"cashfree", "Cashfree"},
	}
	for _, m := range v.PaymentMethods {
		v.ApptOptionsEnabled = append(v.ApptOptionsEnabled, Option{Value: strings.ToLower(m), Label: m})
	}
	v.ProductPayOptions = v.ApptOptionsEnabled
	for _, s := range tv.Services {
		if s.Amount > 0 {
			v.ApptServices = append(v.ApptServices, s)
		}
	}

	// ---- QR customisation -------------------------------------------------
	qr := map[string]string{}
	for _, q := range b.QR {
		qr[q.Key] = q.Value
	}
	v.CustomQR = CustomQR{ApplySetting: qr["applySetting"] == "1", Style: qr["style"], EyeStyle: qr["eye_style"]}
	if c1, ok := qr["qrcode_color"]; ok {
		v.QRColor.QRColor = hexRGB(c1)
	} else {
		v.QRColor.QRColor = RGB{0, 0, 0}
	}
	if bg, ok := qr["background_color"]; ok {
		v.QRColor.BackgroundColor = hexRGB(bg)
	} else {
		v.QRColor.BackgroundColor = RGB{255, 255, 255}
	}
	v.QRCustomSvg = template.HTML(qrSVG(b.CardURLFull, 130))

	// ---- social links (prebuilt HTML like getSocialLink) -------------------
	if tv.SocialLink != nil {
		v.SocialLinks = socialLinks(tv.SocialLink)
	}
	for _, cl := range b.Custom {
		v.CustomLinks = append(v.CustomLinks, CustomLink{
			LinkName: cl.Title, Link: cl.URL, ButtonColor: cl.Color,
			ButtonType: cl.ButtonType, OpenNewTab: b01(cl.OpenNewTab),
			ShowAsButton: b01(cl.ShowAsButton),
		})
	}
	for _, st := range b.Stores {
		v.Stores = append(v.Stores, Store{Name: st.StoreName, Slug: st.URLAlias})
	}

	// ---- languages --------------------------------------------------------
	for _, l := range LangCatalogue {
		v.Languages = append(v.Languages, l)
	}

	// ---- URLs & routes ------------------------------------------------------
	base := strings.TrimSuffix(b.BaseURL, "/")
	v.AppURL = base
	v.AppName = appName
	v.AppFavicon = "/favicon.ico"
	v.AppLogo = "/logo.png"
	v.VcardFavicon = "/favicon.ico"
	if c.ProfileURL != "" {
		v.VcardFavicon = c.ProfileURL
	}
	v.CardURL = fmt.Sprintf("%s/%s", base, alias)
	v.CardURLFull = b.CardURLFull
	v.ProductURL = fmt.Sprintf("%s/products/%d/%s", base, c.ID, alias)
	v.PrivacyURL = fmt.Sprintf("%s/%s/privacy-policy/%d", base, alias, c.ID)
	v.V11ContactURL = fmt.Sprintf("%s/%s/contact", base, alias)
	v.V11BlogURL = fmt.Sprintf("%s/%s/blog", base, alias)
	v.V11PrivacyURL = v.PrivacyURL
	v.V11TermURL = fmt.Sprintf("%s/%s/term-condition/%d", base, alias, c.ID)
	v.LocLang = b.Lang
	v.Now = time.Now().Format("2006-01-02 15:04:05")
	v.LangSession = b.Lang
	v.CSRF = b.CSRF
	v.Auth = b.Auth
	if b.AuthUser != nil {
		v.AuthUserID = strconv.FormatUint(uint64(b.AuthUser.ID), 10)
		v.AuthName = b.AuthUser.FullName()
		v.AuthEmail = b.AuthUser.Email
		v.AuthContact = b.AuthUser.Contact
	}
	v.DatetimeMethod = 1
	v.DefaultCountryCode = "+1"
	v.HideDecimal = 0
	if us["hide_decimal"] == "1" || us["hide_decimal"] == "true" {
		v.HideDecimal = 1
	}
	v.Feat = b.Features
	v.LocParts = strings.Split(c.LocationURL, "/")

	v.R = Routes{
		AddContact:             fmt.Sprintf("%s/%s/vcf", base, alias),
		AppointmentStore:       fmt.Sprintf("%s/vcard/%d/appointment/store", base, c.ID),
		AppointmentStoreV11:    fmt.Sprintf("%s/%s/contact/appointment/store", base, alias),
		SessionTime:            fmt.Sprintf("%s/session-time/%s", base, alias),
		ContactRequestStore:    fmt.Sprintf("%s/contact-request", base),
		EnquiryStore:           fmt.Sprintf("%s/vcard/%d/enquiry/store", base, c.ID),
		PaypalInit:             fmt.Sprintf("%s/paypal-onboard", base),
		Register:               fmt.Sprintf("%s/register", base),
		ShowProducts:           v.ProductURL,
		CheckPassword:          fmt.Sprintf("%s/vcard/%d/check-password", base, c.ID),
		ShowBlog:               v.V11BlogURL,
		ShowBlogSingle:         fmt.Sprintf("%s/%s/blog-single/", base, alias),
		ShowPrivacy:            v.PrivacyURL,
		WhatsappStore:          fmt.Sprintf("%s/whatsapp-store/%s", base, alias),
		RazorpayProductSuccess: fmt.Sprintf("%s/product-razorpay-payment-success", base),
		PortfolioSingle:        fmt.Sprintf("%s/%s/portfolio-single", base, alias),
		PortfolioSingle2:       fmt.Sprintf("%s/%s/portfolio-single-2", base, alias),
		BuyProduct:             fmt.Sprintf("%s/buy-product", base),
		SubscribeEmail:         fmt.Sprintf("%s/%s", base, alias),
		CardShow:               v.CardURL,
	}

	// request path state for the vcard11 nav
	p := strings.TrimPrefix(b.ReqPath, "/")
	v.ReqIs = ReqIs{
		Index:   p == "" || p == "resume",
		Blog:    strings.HasPrefix(p, "blog"),
		Contact: strings.HasPrefix(p, "contact"),
		Privacy: strings.HasPrefix(p, "privacy-policies"),
		Term:    strings.HasPrefix(p, "term-condition"),
	}
	return v
}

// ---- helpers --------------------------------------------------------------

func b01s(s string) int {
	if s == "1" || s == "true" {
		return 1
	}
	return 0
}

func b01(b bool) int {
	if b {
		return 1
	}
	return 0
}

func firstWord(s, def string) string {
	if s == "" {
		return def
	}
	return s
}

func limitRunes(s string, n int, suffix string) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + suffix
}

func toIframes(in []models.Iframe) []Iframe {
	out := make([]Iframe, 0, len(in))
	for _, i := range in {
		out = append(out, Iframe{Url: i.URL})
	}
	return out
}

func embedOf(tag string) *Embed {
	if tag == "" {
		return nil
	}
	return &Embed{Embedtag: tag}
}

func toDynamic(d *models.DynamicVcard) *Dynamic {
	if d == nil {
		return nil
	}
	return &Dynamic{
		PrimaryColor: d.PrimaryColor, BackColor: d.BackColor,
		BackSecondsColor: d.BackSecondsColor, ButtonTextColor: d.ButtonTextColor,
		TextLabelColor: d.TextLabelColor, TextDescriptionColor: d.TextDescriptionColor,
		StickyBar: b01(d.StickyBar), ButtonStyle: d.ButtonStyle,
		CardsBack: d.CardsBack, SocialIconColor: d.SocialIconColor,
	}
}

// buildBDT mirrors the controller's business-hours matrix: every day 1..7
// with "HH:MM - HH:MM" or closed, ordered by week format (1 Mon-first,
// 2 Sun-first).
func buildBDT(hours []models.BusinessHour, weekFormat int) []BDTRow {
	open := map[int]string{}
	for _, h := range hours {
		if h.EndTime == "00:00" {
			continue
		}
		open[h.DayOfWeek] = h.StartTime + " - " + h.EndTime
	}
	order := []int{1, 2, 3, 4, 5, 6, 7}
	if weekFormat == 2 {
		order = []int{7, 1, 2, 3, 4, 5, 6}
	}
	rows := make([]BDTRow, 0, 7)
	for _, d := range order {
		rows = append(rows, BDTRow{Key: d, Day: dowName(d), Time: open[d]})
	}
	return rows
}

func hexRGB(h string) RGB {
	h = strings.TrimPrefix(h, "#")
	if len(h) == 3 {
		h = string([]byte{h[0], h[0], h[1], h[1], h[2], h[2]})
	}
	if len(h) != 6 {
		return RGB{}
	}
	r, _ := strconv.ParseInt(h[0:2], 16, 32)
	g, _ := strconv.ParseInt(h[2:4], 16, 32)
	b, _ := strconv.ParseInt(h[4:6], 16, 32)
	return RGB{int(r), int(g), int(b)}
}

// socialLinks reproduces getSocialLink(): prebuilt anchor HTML rows.
func socialLinks(s *SocialLink) []template.HTML {
	var out []template.HTML
	add := func(href, inner string) {
		href = strings.TrimSpace(href)
		if href == "" {
			return
		}
		if !strings.Contains(href, "://") {
			href = "https://" + href
		}
		out = append(out, template.HTML(`<a href="`+template.HTMLEscapeString(href)+`" target="_blank">`+inner+`</a>`))
	}
	svg := func(label, d string) string {
		return `<i class="` + d + ` icon fa-2x" title="` + label + `"></i>`
	}
	add(s.Facebook, svg("Facebook", "fab fa-facebook"))
	add(s.Twitter, svg("Twitter", "fab fa-twitter"))
	add(s.Instagram, svg("Instagram", "fab fa-instagram"))
	add(s.LinkedIn, svg("Linkedin", "fab fa-linkedin"))
	add(s.Youtube, svg("Youtube", "fab fa-youtube"))
	add(s.WhatsApp, svg("Whatsapp", "fab fa-whatsapp"))
	add(s.Pinterest, svg("Pinterest", "fab fa-pinterest"))
	add(s.Reddit, svg("Reddit", "fab fa-reddit"))
	add(s.Tumblr, svg("Tumblr", "fab fa-tumblr"))
	add(s.Website, svg("Website", "fas fa-globe"))
	return out
}

func currencyOf(id string) (symbol, code string) {
	switch id {
	case "1", "usd":
		return "$", "USD"
	case "2", "eur":
		return "€", "EUR"
	case "3", "gbp":
		return "£", "GBP"
	case "4", "inr":
		return "₹", "INR"
	default:
		return "$", "USD"
	}
}

func gatewayLabel(key string) string {
	labels := map[string]string{
		"stripe_enable": "Stripe", "paypal_enable": "Paypal",
		"paytack_enable": "Paystack", "phonepe_enable": "PhonePe",
		"manually_payment": "Manually", "rozorpay_enable": "Razorpay",
		"mercado_pago_enable": "Mercado Pago", "payfast_enable": "Payfast",
		"sslcommerz_enable": "Sslcommerz", "iyzico_enable": "Iyzico",
		"cashfree_enable": "Cashfree", "flutterwave_enable": "Flutterwave",
	}
	if l, ok := labels[key]; ok {
		return l
	}
	return key
}

// LangCatalogue is the getAllLanguageWithFullData() list: the 13 interface
// languages with their flag images (User::FLAG paths in the original).
var LangCatalogue = []Lang{
	{"en", "English", "assets/img/LanguageImage/english.png", "assets/img/LanguageImage/english.png", true},
	{"ar", "العربية", "assets/img/LanguageImage/arabic.svg", "assets/img/LanguageImage/arabic.svg", true},
	{"zh", "中文", "assets/img/LanguageImage/china.png", "assets/img/LanguageImage/china.png", true},
	{"fr", "Français", "assets/img/LanguageImage/france.png", "assets/img/LanguageImage/france.png", true},
	{"de", "Deutsch", "assets/img/LanguageImage/germany.png", "assets/img/LanguageImage/germany.png", true},
	{"pt", "Português", "assets/img/LanguageImage/portuguese.png", "assets/img/LanguageImage/portuguese.png", true},
	{"ru", "Русский", "assets/img/LanguageImage/russian.jpeg", "assets/img/LanguageImage/russian.jpeg", true},
	{"es", "Español", "assets/img/LanguageImage/spain.png", "assets/img/LanguageImage/spain.png", true},
	{"tr", "Türkçe", "img/LanguageImage/turkish.png", "img/LanguageImage/turkish.png", true},
	{"it", "Italiano", "img/LanguageImage/italian.png", "img/LanguageImage/italian.png", true},
	{"hi", "हिन्दी", "img/LanguageImage/india.png", "img/LanguageImage/india.png", true},
	{"vi", "Tiếng Việt", "img/LanguageImage/Vietnamese.jpg", "img/LanguageImage/Vietnamese.jpg", true},
	{"fa", "فارسی", "", "", false},
}

func langDisplayName(code string) string {
	for _, l := range LangCatalogue {
		if l.IsoCode == code {
			return l.Name
		}
	}
	return "English"
}

// appName is overridden by the settings loader at startup.
var appName = "vCards"

// SetAppName lets the host application inject the configured app name.
func SetAppName(n string) { appName = n }

var _ = math.Floor
