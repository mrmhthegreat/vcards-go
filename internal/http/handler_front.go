package http

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/mrmhthegreat/vcards-go/internal/models"
)

// Home renders the landing page (HomeController@index): hero slider,
// features, how-it-works, testimonials, pricing preview, FAQ and CTA.
func (app *App) Home(c *gin.Context) {
	var sliders []models.FrontSlider
	app.DB.Where("is_active = ?", true).Order("id").Find(&sliders)
	var features []models.FrontFeature
	app.DB.Where("is_active = ?", true).Order("id").Find(&features)
	var testimonials []models.FrontTestimonial
	app.DB.Where("is_active = ?", true).Order("id").Find(&testimonials)
	var faqs []models.FrontFAQ
	app.DB.Where("is_active = ?", true).Order("id").Find(&faqs)
	var plans []models.Plan
	app.DB.Preload("Currency").Preload("Feature").Where("is_active = ?", true).Order("price").Find(&plans)

	app.Renderer.Render(c, http.StatusOK, "front/home", map[string]any{
		"Title":   app.Cfg.AppName,
		"Sliders": sliders, "Features": features, "Testimonials": testimonials,
		"FAQs": faqs, "Plans": plans,
		"IsHome": true,
	})
}

// Pricing lists active plans monthly/yearly (front.pricing).
func (app *App) Pricing(c *gin.Context) {
	var plans []models.Plan
	app.DB.Preload("Currency").Preload("Feature").Where("is_active = ?", true).Order("price").Find(&plans)
	user := CtxUser(c)
	var currentPlanID uint
	if user != nil {
		if _, plan, err := app.Subs.Active(user); err == nil {
			currentPlanID = plan.ID
		}
	}
	app.Renderer.Render(c, http.StatusOK, "front/pricing", map[string]any{
		"Plans": plans, "CurrentPlanID": currentPlanID,
	})
}

// FAQ renders the public FAQ page.
func (app *App) FAQ(c *gin.Context) {
	var faqs []models.FrontFAQ
	app.DB.Where("is_active = ?", true).Order("id").Find(&faqs)
	app.Renderer.Render(c, http.StatusOK, "front/faq", map[string]any{"FAQs": faqs})
}

// BlogList renders the marketing blog index.
func (app *App) BlogList(c *gin.Context) {
	var posts []models.Blog
	app.DB.Where("is_active = ?", true).Order("created_at DESC").Find(&posts)
	app.Renderer.Render(c, http.StatusOK, "front/blog", map[string]any{"Posts": posts})
}

// BlogShow renders one blog post.
func (app *App) BlogShow(c *gin.Context) {
	var post models.Blog
	if err := app.DB.Where("slug = ? AND is_active = ?", c.Param("slug"), true).First(&post).Error; err != nil {
		app.Renderer.Render(c, http.StatusNotFound, "errors/404", nil)
		return
	}
	app.Renderer.Render(c, http.StatusOK, "front/blog_show", map[string]any{"Post": post})
}

// CustomPage renders CMS pages (about, privacy-policy, terms-conditions).
func (app *App) CustomPage(c *gin.Context) {
	var page models.CustomPage
	if err := app.DB.Where("slug = ? AND is_active = ?", c.Param("slug"), true).First(&page).Error; err != nil {
		app.Renderer.Render(c, http.StatusNotFound, "errors/404", nil)
		return
	}
	app.Renderer.Render(c, http.StatusOK, "front/page", map[string]any{"Page": page})
}

// ContactForm shows the contact page.
func (app *App) ContactForm(c *gin.Context) {
	app.Renderer.Render(c, http.StatusOK, "front/contact", nil)
}

// ContactSubmit stores a contact-us submission.
func (app *App) ContactSubmit(c *gin.Context) {
	msg := models.ContactMessage{
		Name:    strings.TrimSpace(c.PostForm("name")),
		Email:   strings.TrimSpace(c.PostForm("email")),
		Phone:   strings.TrimSpace(c.PostForm("phone")),
		Subject: strings.TrimSpace(c.PostForm("subject")),
		Message: strings.TrimSpace(c.PostForm("message")),
	}
	if msg.Name == "" || msg.Email == "" || msg.Message == "" {
		setFlashError(c, "Name, email and message are required.")
		c.Redirect(http.StatusFound, "/contact")
		return
	}
	if err := app.DB.Create(&msg).Error; err != nil {
		setFlashError(c, "Could not send your message, please try again.")
	} else {
		setFlashSuccess(c, "Thanks! Your message has been received.")
	}
	c.Redirect(http.StatusFound, "/contact")
}

// SubscribeEmail stores a newsletter email (original /email-sub route).
func (app *App) SubscribeEmail(c *gin.Context) {
	email := strings.ToLower(strings.TrimSpace(c.PostForm("email")))
	if email == "" || !strings.Contains(email, "@") {
		setFlashError(c, "Please enter a valid email address.")
		c.Redirect(http.StatusFound, "/")
		return
	}
	sub := models.EmailSubscription{Email: email}
	if err := app.DB.Where("email = ?", email).FirstOrCreate(&sub).Error; err == nil {
		setFlashSuccess(c, "You are on the list!")
	}
	c.Redirect(http.StatusFound, redirectBack(c, "/"))
}

// ChangeLanguage switches the interface language (?lang=xx + cookie).
func (app *App) ChangeLanguage(c *gin.Context) {
	lang := strings.ToLower(c.Query("lang"))
	if !i18nHas(lang) {
		lang = "en"
	}
	c.SetCookie("lang", lang, 60*60*24*365, "/", "", false, false)
	if u := CtxUser(c); u != nil {
		u.Language = lang
		app.DB.Model(u).Update("language", lang)
	}
	c.Redirect(http.StatusFound, redirectBack(c, "/"))
}

// CheckEmail is the registration live-check (original /check-email/{email}).
func (app *App) CheckEmail(c *gin.Context) {
	email := strings.ToLower(c.Param("email"))
	var n int64
	app.DB.Model(&models.User{}).Where("email = ?", email).Count(&n)
	c.JSON(http.StatusOK, gin.H{"available": n == 0})
}

// Health is the uptime endpoint.
func (app *App) Health(c *gin.Context) {
	var users int64
	app.DB.Model(&models.User{}).Count(&users)
	c.JSON(http.StatusOK, gin.H{"status": "ok", "version": app.Cfg.Version, "users": users})
}

// Static404 renders the styled 404 page.
func (app *App) Static404(c *gin.Context) {
	app.Renderer.Render(c, http.StatusNotFound, "errors/404", nil)
}

// i18nHas avoids importing i18n just for the check in a hot path.
func i18nHas(lang string) bool {
	for _, l := range supportedLanguages {
		if l == lang {
			return true
		}
	}
	return false
}

var supportedLanguages = []string{"en", "es", "fr", "de", "pt", "ar", "hi", "zh"}
