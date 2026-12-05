package http

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/mrmhthegreat/vcards-go/internal/models"
	"github.com/mrmhthegreat/vcards-go/internal/services"
)

// cardSections is the tab strip rendered on every card edit page.
func cardSections(id uint) []struct{ Key, Label, URL string } {
	base := "/dashboard/cards/" + strconv.Itoa(int(id))
	tabs := []struct{ Key, Label string }{
		{"overview", "Overview"}, {"services", "Services"}, {"products", "Products"},
		{"gallery", "Gallery"}, {"blogs", "Blog"}, {"testimonials", "Testimonials"},
		{"links", "Custom links"}, {"social", "Social links"}, {"hours", "Business hours"},
		{"appointments", "Appointments"},
		{"enquiries", "Enquiries"}, {"analytics", "Analytics"}, {"qr", "QR & sharing"},
	}
	out := make([]struct{ Key, Label, URL string }, 0, len(tabs))
	for _, t := range tabs {
		url := base
		if t.Key != "overview" {
			url = base + "/" + t.Key
		}
		out = append(out, struct{ Key, Label, URL string }{t.Key, t.Label, url})
	}
	return out
}

// cardViewCounts returns the total view count per card using one grouped
// query (previously one COUNT per card, stored in the unrelated MadeBy column).
func (app *App) cardViewCounts(cards []models.Vcard) map[uint]int64 {
	counts := make(map[uint]int64, len(cards))
	if len(cards) == 0 {
		return counts
	}
	ids := make([]uint, 0, len(cards))
	for _, c := range cards {
		ids = append(ids, c.ID)
	}
	var rows []struct {
		VcardID uint
		Total   int64
	}
	app.DB.Model(&models.Analytic{}).
		Select("vcard_id, COUNT(*) AS total").
		Where("vcard_id IN ?", ids).
		Group("vcard_id").
		Scan(&rows)
	for _, r := range rows {
		counts[r.VcardID] = r.Total
	}
	return counts
}

// DashboardIndex shows stats + card list shortcut (DashboardController).
func (app *App) DashboardIndex(c *gin.Context) {
	u := CtxUser(c)
	stats := app.Cards.Stats(u)
	cards := app.Cards.ListForUser(u)
	viewCounts := app.cardViewCounts(cards)
	daysLeft := 0
	if stats.Subscription != nil {
		daysLeft = services.DaysLeft(stats.Subscription)
	}
	app.Renderer.Render(c, http.StatusOK, "dashboard/index", map[string]any{
		"Stats": stats, "Cards": cards, "DaysLeft": daysLeft, "ViewCounts": viewCounts,
	})
}

// CardsList renders the user's cards.
func (app *App) CardsList(c *gin.Context) {
	u := CtxUser(c)
	cards := app.Cards.ListForUser(u)
	app.Renderer.Render(c, http.StatusOK, "dashboard/cards", map[string]any{
		"Cards":      cards,
		"ViewCounts": app.cardViewCounts(cards),
		"CanCreate":  app.Cards.CanCreateCard(u) == nil,
	})
}

// loadTemplates returns the active card templates for the builder with the
// Studio family first (the newest designs lead the picker; everything else
// keeps its original order) and the id new cards should start with.
func (app *App) loadTemplates() ([]models.Template, uint) {
	var all []models.Template
	app.DB.Where("is_active = ?", true).Order("id").Find(&all)
	list := make([]models.Template, 0, len(all))
	for _, t := range all {
		if t.Meta().Group == "studio" {
			list = append(list, t)
		}
	}
	for _, t := range all {
		if t.Meta().Group != "studio" {
			list = append(list, t)
		}
	}
	var first uint
	if len(list) > 0 {
		first = list[0].ID
	}
	return list, first
}

// CardCreateForm shows the builder for a new card.
func (app *App) CardCreateForm(c *gin.Context) {
	u := CtxUser(c)
	if err := app.Cards.CanCreateCard(u); err != nil {
		setFlashError(c, err.Error())
		c.Redirect(http.StatusFound, "/pricing")
		return
	}
	templates, defaultTemplate := app.loadTemplates()
	app.Renderer.Render(c, http.StatusOK, "dashboard/card_create", map[string]any{
		"Templates": templates, "DefaultTemplate": defaultTemplate,
	})
}

// CardCreate stores a new card (VcardController@store).
func (app *App) CardCreate(c *gin.Context) {
	u := CtxUser(c)
	card := cardFromForm(c)
	card.URLAlias = strings.TrimSpace(c.PostForm("url_alias"))
	created, err := app.Cards.Create(u, card)
	if err != nil {
		setFlashError(c, err.Error())
		c.Redirect(http.StatusFound, "/dashboard/cards/create")
		return
	}
	// optional media
	if path, err := saveUpload(c, "cover", app.Cfg.UploadDir); err == nil && path != "" {
		app.DB.Model(created).Update("cover_url", path)
	}
	if path, err := saveUpload(c, "profile", app.Cfg.UploadDir); err == nil && path != "" {
		app.DB.Model(created).Update("profile_url", path)
	}
	setFlashSuccess(c, "vCard created! Add your sections below.")
	c.Redirect(http.StatusFound, "/dashboard/cards/"+strconv.Itoa(int(created.ID)))
}

// CardEditForm shows the overview tab of an existing card.
func (app *App) CardEditForm(c *gin.Context) {
	card, err := ownerOfCard(c, app, paramID(c, "id"))
	if err != nil {
		app.Static404(c)
		return
	}
	templates, defaultTemplate := app.loadTemplates()
	u := CtxUser(c)
	app.Renderer.Render(c, http.StatusOK, "dashboard/card_edit", map[string]any{
		"Card": card, "Templates": templates, "DefaultTemplate": defaultTemplate, "Sections": cardSections(card.ID),
		"AliasAvailable": true,
		"Feature": map[string]bool{
			"password":   app.Cards.FeatureAllowed(u, "password"),
			"custom_css": app.Cards.FeatureAllowed(u, "custom_css"),
			"custom_js":  app.Cards.FeatureAllowed(u, "custom_js"),
		},
	})
}

// CardUpdate saves the overview tab.
func (app *App) CardUpdate(c *gin.Context) {
	card, err := ownerOfCard(c, app, paramID(c, "id"))
	if err != nil {
		app.Static404(c)
		return
	}
	u := CtxUser(c)
	updated := cardFromForm(c)
	updated.ID = card.ID
	updated.TenantID = card.TenantID
	updated.URLAlias = strings.TrimSpace(c.PostForm("url_alias"))
	if updated.URLAlias == "" {
		updated.URLAlias = card.URLAlias
	}
	updated.CoverURL = card.CoverURL
	updated.ProfileURL = card.ProfileURL
	if !app.Cards.FeatureAllowed(u, "password") {
		updated.Password = ""
	} else {
		updated.Password = strings.TrimSpace(c.PostForm("password"))
	}
	if !app.Cards.FeatureAllowed(u, "custom_css") {
		updated.CustomCSS = ""
	}
	if !app.Cards.FeatureAllowed(u, "custom_js") {
		updated.CustomJS = ""
	}
	if err := app.Cards.Update(&updated); err != nil {
		setFlashError(c, err.Error())
		c.Redirect(http.StatusFound, "/dashboard/cards/"+strconv.Itoa(int(card.ID)))
		return
	}
	if path, err := saveUpload(c, "cover", app.Cfg.UploadDir); err == nil && path != "" {
		app.DB.Model(&updated).Update("cover_url", path)
	}
	if path, err := saveUpload(c, "profile", app.Cfg.UploadDir); err == nil && path != "" {
		app.DB.Model(&updated).Update("profile_url", path)
	}
	setFlashSuccess(c, "Card saved.")
	c.Redirect(http.StatusFound, "/dashboard/cards/"+strconv.Itoa(int(card.ID)))
}

// CardToggleStatus flips card visibility (original /vcard/status/{vcard}).
func (app *App) CardToggleStatus(c *gin.Context) {
	card, err := ownerOfCard(c, app, paramID(c, "id"))
	if err != nil {
		app.Static404(c)
		return
	}
	app.DB.Model(card).Update("status", !card.Status)
	setFlashSuccess(c, "Card "+map[bool]string{true: "hidden", false: "activated"}[card.Status]+".")
	c.Redirect(http.StatusFound, "/dashboard/cards")
}

// CardDelete removes a card and its sections.
func (app *App) CardDelete(c *gin.Context) {
	card, err := ownerOfCard(c, app, paramID(c, "id"))
	if err != nil {
		app.Static404(c)
		return
	}
	if err := app.Cards.Delete(card); err != nil {
		setFlashError(c, "Could not delete the card.")
	} else {
		setFlashSuccess(c, "Card deleted.")
	}
	c.Redirect(http.StatusFound, "/dashboard/cards")
}

// cardFromForm binds the builder form into a Vcard model.
func cardFromForm(c *gin.Context) models.Vcard {
	return models.Vcard{
		Name:            strings.TrimSpace(c.PostForm("name")),
		Occupation:      strings.TrimSpace(c.PostForm("occupation")),
		FirstName:       strings.TrimSpace(c.PostForm("first_name")),
		LastName:        strings.TrimSpace(c.PostForm("last_name")),
		Email:           strings.TrimSpace(c.PostForm("email")),
		AltEmail:        strings.TrimSpace(c.PostForm("alternative_email")),
		RegionCode:      strings.TrimSpace(c.PostForm("region_code")),
		Phone:           strings.TrimSpace(c.PostForm("phone")),
		AltPhone:        strings.TrimSpace(c.PostForm("alternative_phone")),
		Location:        strings.TrimSpace(c.PostForm("location")),
		Company:         strings.TrimSpace(c.PostForm("company")),
		JobTitle:        strings.TrimSpace(c.PostForm("job_title")),
		DOB:             strings.TrimSpace(c.PostForm("dob")),
		Description:     strings.TrimSpace(c.PostForm("description")),
		TemplateID:      uintForm(c, "template_id"),
		ShareBtn:        parseBoolForm(c.PostForm("share_btn")),
		Status:          parseBoolForm(formOr(c, "status", "1")),
		Branding:        parseBoolForm(c.PostForm("branding")),
		FontFamily:      formOr(c, "font_family", "Poppins"),
		FontSize:        strings.TrimSpace(c.PostForm("font_size")),
		CustomCSS:       strings.TrimSpace(c.PostForm("custom_css")),
		CustomJS:        strings.TrimSpace(c.PostForm("custom_js")),
		PrimaryColor:    formOr(c, "primary_color", "#6366f1"),
		BackgroundColor: formOr(c, "background_color", "#ffffff"),
		TextColor:       formOr(c, "text_color", "#111827"),
		Language:        formOr(c, "language", "en"),
	}
}

func uintForm(c *gin.Context, key string) uint {
	n, _ := strconv.Atoi(c.PostForm(key))
	if n < 0 {
		return 0
	}
	return uint(n)
}

func paramID(c *gin.Context, key string) uint {
	n, _ := strconv.Atoi(c.Param(key))
	return uint(n)
}
