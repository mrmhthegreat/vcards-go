package http

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/mrmhthegreat/vcards-go/internal/models"
	"github.com/mrmhthegreat/vcards-go/internal/services"
)

// ---- auth -------------------------------------------------------------------

// APIRegister creates an account and returns a bearer token.
func (app *App) APIRegister(c *gin.Context) {
	var req struct {
		FirstName string `json:"first_name" binding:"required"`
		LastName  string `json:"last_name" binding:"required"`
		Email     string `json:"email" binding:"required,email"`
		Password  string `json:"password" binding:"required,min=8"`
		Contact   string `json:"contact"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, JSONError{Message: err.Error()})
		return
	}
	user, err := app.Auth.Register(req.FirstName, req.LastName, req.Email, req.Password, req.Contact)
	if err != nil {
		c.JSON(http.StatusConflict, JSONError{Message: err.Error()})
		return
	}
	token := app.issueToken(user, "api-register")
	c.JSON(http.StatusCreated, gin.H{"user": user, "token": token.Plain})
}

// APILogin exchanges credentials for a bearer token (Sanctum style).
func (app *App) APILogin(c *gin.Context) {
	var req struct {
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, JSONError{Message: err.Error()})
		return
	}
	user, err := app.Auth.Login(req.Email, req.Password, ClientIP(c))
	if err != nil {
		c.JSON(http.StatusUnauthorized, JSONError{Message: err.Error()})
		return
	}
	token := app.issueToken(user, "api-login")
	c.JSON(http.StatusOK, gin.H{"user": user, "token": token.Plain})
}

// APILogout revokes the presented token.
func (app *App) APILogout(c *gin.Context) {
	raw := strings.TrimPrefix(c.GetHeader("Authorization"), "Bearer ")
	sum := sha256.Sum256([]byte(raw))
	app.DB.Where("token = ?", hex.EncodeToString(sum[:])).Delete(&models.PersonalAccessToken{})
	c.JSON(http.StatusOK, gin.H{"message": "token revoked"})
}

// issueToken creates a personal access token; only the SHA-256 hash is stored.
func (app *App) issueToken(user *models.User, name string) struct{ Plain string } {
	raw := randomHex(24)
	sum := sha256.Sum256([]byte(raw))
	token := models.PersonalAccessToken{
		TokenableType: "user", TokenableID: user.ID, Name: name,
		Token: hex.EncodeToString(sum[:]), Abilities: `["*"]`,
	}
	if err := app.DB.Create(&token).Error; err != nil {
		return struct{ Plain string }{}
	}
	return struct{ Plain string }{raw}
}

// APIMe returns the authenticated user.
func (app *App) APIMe(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"user": CtxUser(c)})
}

// APIUpdateMe updates the profile via API.
func (app *App) APIUpdateMe(c *gin.Context) {
	u := CtxUser(c)
	var req struct {
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
		Contact   string `json:"contact"`
		Language  string `json:"language"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, JSONError{Message: err.Error()})
		return
	}
	_ = app.Auth.UpdateProfile(u, req.FirstName, req.LastName, req.Contact, req.Language)
	c.JSON(http.StatusOK, gin.H{"user": u})
}

// ---- tokens -------------------------------------------------------------------

// APIListTokens lists the user's tokens (masked).
func (app *App) APIListTokens(c *gin.Context) {
	var tokens []models.PersonalAccessToken
	app.DB.Where("tokenable_type = ? AND tokenable_id = ?", "user", CtxUser(c).ID).
		Order("created_at DESC").Find(&tokens)
	c.JSON(http.StatusOK, gin.H{"tokens": tokens})
}

// APICreateToken issues a new named token.
func (app *App) APICreateToken(c *gin.Context) {
	var req struct {
		Name string `json:"name" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, JSONError{Message: err.Error()})
		return
	}
	t := app.issueToken(CtxUser(c), req.Name)
	c.JSON(http.StatusCreated, gin.H{"token": t.Plain, "note": "store this token now, it will not be shown again"})
}

// APIDeleteToken revokes a token by id.
func (app *App) APIDeleteToken(c *gin.Context) {
	app.DB.Where("id = ? AND tokenable_type = ? AND tokenable_id = ?",
		paramID(c, "id"), "user", CtxUser(c).ID).Delete(&models.PersonalAccessToken{})
	c.JSON(http.StatusOK, gin.H{"message": "token deleted"})
}

// ---- public endpoints ------------------------------------------------------------

// APIListPlans lists active plans with features.
func (app *App) APIListPlans(c *gin.Context) {
	var plans []models.Plan
	app.DB.Preload("Currency").Preload("Feature").Where("is_active = ?", true).Order("price").Find(&plans)
	c.JSON(http.StatusOK, gin.H{"plans": plans})
}

// APIListTemplates lists card templates.
func (app *App) APIListTemplates(c *gin.Context) {
	var templates []models.Template
	app.DB.Where("is_active = ?", true).Find(&templates)
	c.JSON(http.StatusOK, gin.H{"templates": templates})
}

// APIPublicCard returns a card with all sections by alias.
func (app *App) APIPublicCard(c *gin.Context) {
	card, err := app.Cards.FindByAlias(c.Param("alias"))
	if err != nil || !card.Status {
		c.JSON(http.StatusNotFound, JSONError{Message: "card not found"})
		return
	}
	if card.Password != "" {
		c.JSON(http.StatusLocked, JSONError{Message: "card is password protected"})
		return
	}
	app.Analytics.RecordView(card, sessionFingerprint(c), c.Request.URL.String(),
		services.SourceForRequest(c.GetHeader("Referer")), ClientIP(c), card.Language,
		c.GetHeader("User-Agent"))
	c.JSON(http.StatusOK, gin.H{"card": card, "qr": app.Cfg.AppURL + "/" + card.URLAlias + "/qr.png"})
}

// ---- cards CRUD --------------------------------------------------------------------

// APIListCards lists the user's cards.
func (app *App) APIListCards(c *gin.Context) {
	cards := app.Cards.ListForUser(CtxUser(c))
	c.JSON(http.StatusOK, gin.H{"cards": cards})
}

// APICreateCard creates a card (plan limits enforced).
func (app *App) APICreateCard(c *gin.Context) {
	u := CtxUser(c)
	var card models.Vcard
	if err := c.ShouldBindJSON(&card); err != nil {
		c.JSON(http.StatusUnprocessableEntity, JSONError{Message: err.Error()})
		return
	}
	created, err := app.Cards.Create(u, card)
	if err != nil {
		status := http.StatusBadRequest
		if err == services.ErrCardLimitReached {
			status = http.StatusPaymentRequired
		}
		c.JSON(status, JSONError{Message: err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"card": created})
}

// APIGetCard returns one owned card with sections.
func (app *App) APIGetCard(c *gin.Context) {
	card, err := ownerOfCard(c, app, paramID(c, "id"))
	if err != nil {
		c.JSON(http.StatusNotFound, JSONError{Message: "card not found"})
		return
	}
	app.DB.Preload("Services").Preload("Blogs").Preload("Testimonials").
		Preload("SocialLink").Preload("BusinessHours").Preload("CustomLinks").
		Preload("GalleryImages").Preload("Products").First(card, card.ID)
	c.JSON(http.StatusOK, gin.H{"card": card})
}

// APIUpdateCard updates a card.
func (app *App) APIUpdateCard(c *gin.Context) {
	card, err := ownerOfCard(c, app, paramID(c, "id"))
	if err != nil {
		c.JSON(http.StatusNotFound, JSONError{Message: "card not found"})
		return
	}
	var patch models.Vcard
	if err := c.ShouldBindJSON(&patch); err != nil {
		c.JSON(http.StatusUnprocessableEntity, JSONError{Message: err.Error()})
		return
	}
	if patch.URLAlias == "" {
		patch.URLAlias = card.URLAlias
	}
	patch.ID = card.ID
	patch.TenantID = card.TenantID
	patch.CoverURL = card.CoverURL
	patch.ProfileURL = card.ProfileURL
	if err := app.Cards.Update(&patch); err != nil {
		c.JSON(http.StatusConflict, JSONError{Message: err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"card": &patch})
}

// APIDeleteCard deletes a card.
func (app *App) APIDeleteCard(c *gin.Context) {
	card, err := ownerOfCard(c, app, paramID(c, "id"))
	if err != nil {
		c.JSON(http.StatusNotFound, JSONError{Message: "card not found"})
		return
	}
	if err := app.Cards.Delete(card); err != nil {
		c.JSON(http.StatusInternalServerError, JSONError{Message: err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "card deleted"})
}

// APICardAnalytics returns the analytics summary.
func (app *App) APICardAnalytics(c *gin.Context) {
	card, err := ownerOfCard(c, app, paramID(c, "id"))
	if err != nil {
		c.JSON(http.StatusNotFound, JSONError{Message: "card not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"summary": app.Analytics.SummaryForCard(card.ID)})
}

// APICardEnquiries lists enquiries submitted to a card.
func (app *App) APICardEnquiries(c *gin.Context) {
	card, err := ownerOfCard(c, app, paramID(c, "id"))
	if err != nil {
		c.JSON(http.StatusNotFound, JSONError{Message: "card not found"})
		return
	}
	var enquiries []models.Enquiry
	app.DB.Where("vcard_id = ?", card.ID).Order("id DESC").Find(&enquiries)
	c.JSON(http.StatusOK, gin.H{"enquiries": enquiries})
}

// ---- admin endpoints ------------------------------------------------------------------

// APIAdminUsers lists all users.
func (app *App) APIAdminUsers(c *gin.Context) {
	var users []models.User
	app.DB.Order("created_at DESC").Limit(500).Find(&users)
	c.JSON(http.StatusOK, gin.H{"users": users})
}

// APIAdminStats returns platform totals.
func (app *App) APIAdminStats(c *gin.Context) {
	var users, cards, subs int64
	app.DB.Model(&models.User{}).Count(&users)
	app.DB.Model(&models.Vcard{}).Count(&cards)
	app.DB.Model(&models.Subscription{}).Where("status = ?", true).Count(&subs)
	var revenue float64
	app.DB.Model(&models.Transaction{}).Where("status = ?", 1).
		Select("COALESCE(SUM(amount), 0)").Scan(&revenue)
	c.JSON(http.StatusOK, gin.H{
		"users": users, "cards": cards, "active_subscriptions": subs,
		"revenue": revenue, "generated_at": time.Now().UTC(),
	})
}
