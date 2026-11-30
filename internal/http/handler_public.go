package http

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/mrmhthegreat/vcards-go/internal/models"
	"github.com/mrmhthegreat/vcards-go/internal/services"
	"github.com/mrmhthegreat/vcards-go/internal/utils"
)

// templatePage maps Template.Path to the rendered page. All 42 themes of
// the original (vcard1..vcard42) render through the master theme template;
// the legacy t1..t4 keys are kept for databases seeded by older builds.
func templatePage(path string) string {
	switch path {
	case "t2", "t3", "t4":
		return "vcards/" + path
	default:
		return "vcards/theme"
	}
}

// PublicCard is the catch-all /{urlAlias} route — the heart of the product.
// It renders the card's template, records analytics and handles the card
// password lock (original: VcardController@show + unlock).
func (app *App) PublicCard(c *gin.Context) {
	path := strings.Trim(c.Request.URL.Path, "/")
	if path == "" || strings.Contains(path, "/") {
		app.Static404(c)
		return
	}
	if utils.IsReservedAlias(path) {
		app.Static404(c)
		return
	}
	card, err := app.Cards.FindByAlias(path)
	if err != nil {
		app.Static404(c)
		return
	}
	if !card.Status {
		app.Renderer.Render(c, http.StatusNotFound, "errors/404", nil)
		return
	}

	// password protection
	if card.Password != "" {
		unlocked := sessionString(c, "card_unlock_"+strconv.Itoa(int(card.ID)))
		if unlocked != "1" {
			app.Renderer.Render(c, http.StatusOK, "vcards/lock", map[string]any{"Card": card})
			return
		}
	}

	// analytics (skip when just viewing QR/vcf assets)
	app.Analytics.RecordView(card,
		sessionFingerprint(c), c.Request.URL.String(),
		services.SourceForRequest(c.GetHeader("Referer")),
		ClientIP(c), card.Language, c.GetHeader("User-Agent"))

	// 1:1 original template rendering through the cardview registry
	app.renderCardView(c, card, "")
}

func (app *App) cardOwner(card *models.Vcard) *models.User {
	var user models.User
	if err := app.DB.Where("tenant_id = ?", card.TenantID).First(&user).Error; err != nil {
		return nil
	}
	return &user
}

// sessionFingerprint is a coarse visitor id for analytics.
func sessionFingerprint(c *gin.Context) string {
	return services.SessionFingerprint(ClientIP(c), c.GetHeader("User-Agent"), cardLangOrEn(c))
}

func cardLangOrEn(c *gin.Context) string {
	if l := c.GetHeader("Accept-Language"); l != "" {
		return l
	}
	return "en"
}

// CardUnlock handles the password form of a protected card.
func (app *App) CardUnlock(c *gin.Context) {
	alias := strings.Trim(c.Request.URL.Path, "/")
	parts := strings.SplitN(alias, "/", 3)
	if len(parts) != 2 || parts[1] != "unlock" {
		app.Static404(c)
		return
	}
	card, err := app.Cards.FindByAlias(parts[0])
	if err != nil {
		app.Static404(c)
		return
	}
	if c.PostForm("password") != card.Password {
		setFlashError(c, "Wrong password, please try again.")
		c.Redirect(http.StatusFound, "/"+card.URLAlias)
		return
	}
	setSession(c, "card_unlock_"+strconv.Itoa(int(card.ID)), "1")
	c.Redirect(http.StatusFound, "/"+card.URLAlias)
}

// CardQR serves the card's QR code PNG (original /qr code routes).
func (app *App) CardQR(c *gin.Context) {
	card, err := app.Cards.FindByAlias(c.Param("alias"))
	if err != nil {
		app.Static404(c)
		return
	}
	size, _ := strconv.Atoi(c.DefaultQuery("size", "360"))
	if size < 120 {
		size = 120
	}
	if size > 1000 {
		size = 1000
	}
	png, err := services.QRCodePNG(app.Cfg.AppURL+"/"+card.URLAlias, size)
	if err != nil {
		c.String(http.StatusInternalServerError, "qr generation failed")
		return
	}
	if c.Query("download") == "1" {
		c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s-qr.png", card.URLAlias))
	}
	c.Data(http.StatusOK, "image/png", png)
}

// CardVCF downloads the contact as a .vcf file (Save contact button).
func (app *App) CardVCF(c *gin.Context) {
	card, err := app.Cards.FindByAlias(c.Param("alias"))
	if err != nil || !card.Status {
		app.Static404(c)
		return
	}
	vcf := services.BuildVCF(card, app.Cfg.AppURL+"/"+card.URLAlias)
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s.vcf", card.URLAlias))
	c.Data(http.StatusOK, "text/vcard; charset=utf-8", []byte(vcf))
}

// CardEnquiry stores a public contact form submission and notifies the owner.
func (app *App) CardEnquiry(c *gin.Context) {
	card, err := app.Cards.FindByAlias(c.Param("alias"))
	if err != nil || !card.Status {
		app.Static404(c)
		return
	}
	enq := models.Enquiry{
		VcardID: card.ID,
		Name:    strings.TrimSpace(c.PostForm("name")),
		Email:   strings.TrimSpace(c.PostForm("email")),
		Phone:   strings.TrimSpace(c.PostForm("phone")),
		Message: strings.TrimSpace(c.PostForm("message")),
	}
	if enq.Name == "" || enq.Email == "" || enq.Message == "" {
		setFlashError(c, "Please fill in your name, email and message.")
		c.Redirect(http.StatusFound, "/"+card.URLAlias+"#contact")
		return
	}
	if err := app.DB.Create(&enq).Error; err != nil {
		setFlashError(c, "Could not send your message, please try later.")
		c.Redirect(http.StatusFound, "/"+card.URLAlias+"#contact")
		return
	}
	if owner := app.cardOwner(card); owner != nil && owner.Email != "" {
		services.SendTemplateEmail(app.Mailer, owner.Email, "New enquiry on "+card.Name, "enquiry", map[string]any{
			"CardName": card.Name, "Name": enq.Name, "Email": enq.Email,
			"Phone": enq.Phone, "Message": enq.Message,
		})
	}
	setFlashSuccess(c, "Thanks! Your message has been sent.")
	c.Redirect(http.StatusFound, "/"+card.URLAlias+"#contact")
}

// CheckAlias is the builder's live alias availability check
// (original GET /check-url-alias-available/{alias}).
func (app *App) CheckAlias(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"available": app.Cards.AliasAvailable(c.Param("alias"))})
}
