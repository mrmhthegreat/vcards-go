package http

import (
	"bytes"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"

	"github.com/mrmhthegreat/vcards-go/internal/cardview"
	"github.com/mrmhthegreat/vcards-go/internal/models"
	"github.com/mrmhthegreat/vcards-go/internal/services"
)

// buildCardView assembles the cardview.View for a card — the direct port of
// VcardController::show()'s compact() data in the original.
func (app *App) buildCardView(c *gin.Context, card *models.Vcard, sub string) (*cardview.View, models.Template, error) {
	// eager-load the relations the templates render (Vcard::with([...]))
	var sections models.VcardSection
	app.DB.Where("vcard_id = ?", card.ID).First(&sections)
	var banner models.Banner
	app.DB.Where("vcard_id = ?", card.ID).First(&banner)
	var iframes []models.Iframe
	app.DB.Where("vcard_id = ?", card.ID).Find(&iframes)
	var dynamic models.DynamicVcard
	app.DB.Where("vcard_id = ?", card.ID).First(&dynamic)
	var appt models.AppointmentDetail
	app.DB.Where("vcard_id = ?", card.ID).First(&appt)
	var payLinks []models.VcardPaymentLink
	app.DB.Where("vcard_id = ?", card.ID).Find(&payLinks)
	var userSets []models.UserSetting
	owner := app.cardOwner(card)
	if owner != nil {
		app.DB.Where("user_id = ?", owner.ID).Find(&userSets)
	}
	var qrEdits []models.QrcodeEdit
	app.DB.Where("vcard_id = ?", card.ID).Find(&qrEdits)
	var stores []models.WhatsAppStore
	if owner != nil && app.Cards.FeatureAllowed(owner, "whatsapp_store") {
		app.DB.Where("tenant_id = ? AND status = ?", card.TenantID, true).Find(&stores)
	}

	// relations on the card itself
	app.DB.Where("vcard_id = ?", card.ID).Find(&card.Services)
	app.DB.Where("vcard_id = ?", card.ID).Order("id desc").Find(&card.Blogs)
	app.DB.Where("vcard_id = ?", card.ID).Find(&card.Testimonials)
	app.DB.Where("vcard_id = ?", card.ID).Find(&card.GalleryImages)
	app.DB.Where("vcard_id = ?", card.ID).Find(&card.GalleryCategories)
	app.DB.Where("vcard_id = ?", card.ID).Find(&card.BusinessHours)
	app.DB.Where("vcard_id = ?", card.ID).Find(&card.CustomLinks)
	app.DB.Where("vcard_id = ?", card.ID).Order("id desc").Find(&card.Products)
	var sl models.SocialLink
	if err := app.DB.Where("vcard_id = ?", card.ID).First(&sl).Error; err == nil {
		card.SocialLink = &sl
	}

	var tpl models.Template
	app.DB.First(&tpl, card.TemplateID)

	// feature gating mirrors checkFeature() on the owner's plan. Cards without
	// a resolvable owner keep everything on (nothing to gate against).
	allow := func(key string) bool {
		return owner == nil || app.Cards.FeatureAllowed(owner, key)
	}
	// "advanced" exists only when the plan includes at least one advanced
	// capability; without it the templates always show the "Made by" footer.
	var advanced *cardview.AdvancedFeat
	if allow("hide_branding") || allow("custom_css") || allow("custom_js") || allow("password") {
		advanced = &cardview.AdvancedFeat{HideBranding: allow("hide_branding")}
	}
	feats := cardview.Features{
		SEO:               allow("seo"),
		Password:          allow("password"),
		CustomFonts:       allow("custom_fonts"),
		SocialLinks:       allow("social_links"),
		Blog:              allow("blog"),
		Testimonials:      allow("testimonials"),
		Products:          allow("products_services"),
		Services:          allow("products_services"),
		Gallery:           allow("gallery"),
		Appointments:      allow("appointments"),
		AdvancedCustomCss: allow("custom_css"),
		AdvancedCustomJs:  allow("custom_js"),
		AdvancedPassword:  allow("password"),
		Advanced:          advanced,
		// no plan switch exists for these; they stay available to every plan
		CustomLinks: true, BusinessHours: true, Iframes: true,
		InstaEmbed: true, LinkedinEmbed: true, PaymentLink: true,
	}

	scheme := "http"
	if c.Request.TLS != nil || c.GetHeader("X-Forwarded-Proto") == "https" {
		scheme = "https"
	}
	baseURL := scheme + "://" + c.Request.Host

	var blogSingle models.VcardBlog
	if id := c.Param("id"); id != "" {
		if bid, err := strconv.Atoi(id); err == nil {
			app.DB.First(&blogSingle, bid)
		}
	}

	lang := cardLangOrEn(c)
	unlocked := sessionString(c, "card_unlock_"+strconv.Itoa(int(card.ID))) == "1"
	auth := CtxUser(c) != nil
	var authUser *models.User
	if u := CtxUser(c); u != nil {
		authUser = u
	}

	hasSub := false
	if owner != nil {
		var cnt int64
		app.DB.Model(&models.Subscription{}).
			Where("tenant_id = ? AND status = ?", card.TenantID, 1).Count(&cnt)
		hasSub = cnt > 0
	}

	b := &cardview.Builder{
		Card: card, Owner: owner, Sections: &sections, Banner: &banner,
		Iframes: iframes, Dynamic: &dynamic, Appt: &appt, Links: payLinks,
		Custom: card.CustomLinks, UserSets: userSets, QR: qrEdits, Stores: stores,
		Template: tpl,
		Lang:     lang, BaseURL: baseURL,
		CardURLFull: baseURL + c.Request.URL.String(),
		CSRF:        c.GetString("csrf"),
		Auth:        auth, AuthUser: authUser,
		ReqPath:  sub,
		Features: feats, HasSub: hasSub,
	}
	_ = unlocked
	return b.Build(), tpl, nil
}

// renderCardView resolves the template and renders it through the registry.
func (app *App) renderCardView(c *gin.Context, card *models.Vcard, sub string) {
	v, tpl, err := app.buildCardView(c, card, sub)
	if err != nil {
		app.Static404(c)
		return
	}
	if tpl.Name == "" {
		tpl.ID = card.TemplateID
		tpl.Name = fmt.Sprintf("vcard%d", card.TemplateID)
	}
	if v.PasswordUnlocked == false && card.Password != "" {
		if sessionString(c, "card_unlock_"+strconv.Itoa(int(card.ID))) != "1" {
			app.Renderer.Render(c, http.StatusOK, "vcards/lock", map[string]any{"Card": card})
			return
		}
	}
	// vcard11 subpages render their own page file (original: vcard11.{reqpage})
	kind := "vcard"
	if tpl.ID >= 39 && tpl.ID <= 64 {
		kind = "oldvcard"
	}
	if tpl.Name == "vcard11" && sub == "" {
		sub = "index"
	}
	name := tpl.Name
	if kind == "oldvcard" && strings.HasPrefix(name, "oldVcard") {
		name = "vcard" + strings.TrimPrefix(name, "oldVcard")
	}
	if tpl.Name == "vcard11" && sub != "" {
		switch sub {
		case "index", "blog", "contact", "resume", "portfolio-single", "portfolio-single-2",
			"blog-single", "privacy-policies", "term-condition", "appointment":
			// pass through to the subpage template below
		default:
			sub = ""
		}
	}
	var buf bytes.Buffer
	if tpl.Name == "vcard11" && sub != "" {
		if err := app.CardViews.Execute(&buf, v.LangSession, "vcard11", sub, v); err != nil {
			log.Printf("card render vcard11/%s: %v", sub, err)
			app.Static404(c)
			return
		}
		c.Data(http.StatusOK, "text/html; charset=utf-8", injectFlashToast(c, buf.Bytes()))
		return
	}
	if err := app.CardViews.Execute(&buf, v.LangSession, kind, name, v); err != nil {
		log.Printf("card render %s/%s: %v", kind, name, err)
		app.Static404(c)
		return
	}
	c.Data(http.StatusOK, "text/html; charset=utf-8", injectFlashToast(c, buf.Bytes()))
}

// CardProducts renders the /products/{id}/{alias} product listing page.
func (app *App) CardProducts(c *gin.Context) {
	alias := c.Param("alias")
	card, err := app.Cards.FindByAlias(alias)
	if err != nil {
		app.Static404(c)
		return
	}
	v, tpl, _ := app.buildCardView(c, card, "")
	kind := "products"
	name := tpl.Name
	if tpl.ID >= 39 && tpl.ID <= 64 {
		kind = "oldproducts"
		if strings.HasPrefix(name, "oldVcard") {
			name = "vcard" + strings.TrimPrefix(name, "oldVcard")
		}
	}
	if tpl.Name == "" {
		name = "vcard1"
	}
	var buf bytes.Buffer
	if err := app.CardViews.Execute(&buf, v.LangSession, kind, name, v); err != nil {
		buf.Reset()
		if err2 := app.CardViews.Execute(&buf, v.LangSession, kind, "vcard1", v); err2 != nil {
			app.Static404(c)
			return
		}
	}
	c.Data(http.StatusOK, "text/html; charset=utf-8", buf.Bytes())
}

// CardSubPage handles the vcard11 multipage routes: /{alias}/blog, /contact,
// /resume, /portfolio-single(-2), /blog-single/{id}, /privacy-policies/{id},
// /term-condition/{id} — all served by VcardController::show() in the
// original with the reqpage suffix selecting the Blade file.
func (app *App) CardSubPage(c *gin.Context) {
	alias := c.Param("alias")
	sub := c.Param("sub")
	if strings.Contains(sub, "/") {
		// /{alias}/blog-single/{id} style: first segment selects the page
		parts := strings.SplitN(sub, "/", 2)
		sub = parts[0]
	}
	card, err := app.Cards.FindByAlias(alias)
	if err != nil {
		app.Static404(c)
		return
	}
	if !card.Status {
		app.Renderer.Render(c, http.StatusNotFound, "errors/404", nil)
		return
	}
	// analytics
	app.Analytics.RecordView(card, sessionFingerprint(c), c.Request.URL.String(),
		services.SourceForRequest(c.GetHeader("Referer")), ClientIP(c), card.Language,
		c.GetHeader("User-Agent"))
	app.renderCardView(c, card, sub)
}

// CardLanguageSwitch ports GET /language/{languageName}/{alias}.
func (app *App) CardLanguageSwitch(c *gin.Context) {
	lang := c.Param("languageName")
	alias := c.Param("alias")
	sessions.Default(c).Set("languageChange_"+alias, lang)
	_ = sessions.Default(c).Save()
	c.Redirect(http.StatusFound, "/"+alias)
}
