package http

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/mrmhthegreat/vcards-go/internal/models"
	"github.com/mrmhthegreat/vcards-go/internal/utils"
)

func jsonUnmarshalString(raw string, v any) error {
	return json.Unmarshal([]byte(raw), v)
}

func nowUTC() time.Time { return time.Now().UTC() }

// ---- Admin: dashboard, users, cards -----------------------------------------

// AdminIndex shows platform-wide stats.
func (app *App) AdminIndex(c *gin.Context) {
	var users, cards, subs, views, enquiries int64
	app.DB.Model(&models.User{}).Count(&users)
	app.DB.Model(&models.Vcard{}).Count(&cards)
	app.DB.Model(&models.Subscription{}).Where("status = ?", true).Count(&subs)
	app.DB.Model(&models.Analytic{}).Count(&views)
	app.DB.Model(&models.Enquiry{}).Count(&enquiries)
	var revenue float64
	app.DB.Model(&models.Transaction{}).Where("status = ?", 1).Select("COALESCE(SUM(amount), 0)").Scan(&revenue)

	var recentUsers []models.User
	app.DB.Order("created_at DESC").Limit(8).Find(&recentUsers)
	var recentCards []models.Vcard
	app.DB.Order("created_at DESC").Limit(8).Find(&recentCards)

	app.Renderer.Render(c, http.StatusOK, "admin/index", map[string]any{
		"Users": users, "Cards": cards, "ActiveSubs": subs, "Views": views,
		"Enquiries": enquiries, "Revenue": revenue,
		"RecentUsers": recentUsers, "RecentCards": recentCards,
	})
}

// AdminUsers lists users with search.
func (app *App) AdminUsers(c *gin.Context) {
	q := c.Query("q")
	users := []models.User{}
	db := app.DB.Order("created_at DESC").Limit(200)
	if q != "" {
		db = db.Where("email LIKE ? OR first_name LIKE ? OR last_name LIKE ?", "%"+q+"%", "%"+q+"%", "%"+q+"%")
	}
	db.Find(&users)
	app.Renderer.Render(c, http.StatusOK, "admin/users", map[string]any{"Users": users, "Query": q})
}

// AdminUserToggle enables/disables an account.
func (app *App) AdminUserToggle(c *gin.Context) {
	var user models.User
	if err := app.DB.First(&user, paramID(c, "id")).Error; err != nil {
		app.Static404(c)
		return
	}
	if user.IsSuperAdmin() {
		setFlashError(c, "You cannot disable a super admin.")
	} else {
		app.DB.Model(&user).Update("is_active", !user.IsActive)
		setFlashSuccess(c, "User "+map[bool]string{true: "disabled", false: "enabled"}[user.IsActive]+".")
	}
	c.Redirect(http.StatusFound, "/admin/users")
}

// AdminUserDelete removes a user and its tenant data.
func (app *App) AdminUserDelete(c *gin.Context) {
	var user models.User
	if err := app.DB.First(&user, paramID(c, "id")).Error; err != nil {
		app.Static404(c)
		return
	}
	if user.IsSuperAdmin() {
		setFlashError(c, "You cannot delete a super admin.")
		c.Redirect(http.StatusFound, "/admin/users")
		return
	}
	cards := []models.Vcard{}
	app.DB.Where("tenant_id = ?", user.TenantID).Find(&cards)
	for i := range cards {
		_ = app.Cards.Delete(&cards[i])
	}
	app.DB.Where("tenant_id = ?", user.TenantID).Delete(&models.Subscription{})
	app.DB.Where("tenant_id = ?", user.TenantID).Delete(&models.Transaction{})
	app.DB.Delete(&user)
	setFlashSuccess(c, "User and all tenant data deleted.")
	c.Redirect(http.StatusFound, "/admin/users")
}

// AdminCards lists every card on the platform.
func (app *App) AdminCards(c *gin.Context) {
	q := c.Query("q")
	cards := []models.Vcard{}
	db := app.DB.Order("created_at DESC").Limit(200)
	if q != "" {
		db = db.Where("name LIKE ? OR url_alias LIKE ?", "%"+q+"%", "%"+q+"%")
	}
	db.Find(&cards)
	app.Renderer.Render(c, http.StatusOK, "admin/cards", map[string]any{"Cards": cards, "Query": q})
}

// AdminCardToggle flips a card's visibility.
func (app *App) AdminCardToggle(c *gin.Context) {
	var card models.Vcard
	if err := app.DB.First(&card, paramID(c, "id")).Error; err != nil {
		app.Static404(c)
		return
	}
	app.DB.Model(&card).Update("status", !card.Status)
	setFlashSuccess(c, "Card updated.")
	c.Redirect(http.StatusFound, "/admin/cards")
}

// AdminCardDelete removes a card.
func (app *App) AdminCardDelete(c *gin.Context) {
	var card models.Vcard
	if err := app.DB.First(&card, paramID(c, "id")).Error; err != nil {
		app.Static404(c)
		return
	}
	_ = app.Cards.Delete(&card)
	setFlashSuccess(c, "Card deleted.")
	c.Redirect(http.StatusFound, "/admin/cards")
}

// ---- Admin: plans -------------------------------------------------------------

// AdminPlans lists plans with features.
func (app *App) AdminPlans(c *gin.Context) {
	var plans []models.Plan
	app.DB.Preload("Currency").Preload("Feature").Order("price").Find(&plans)
	var currencies []models.Currency
	app.DB.Order("id").Find(&currencies)
	app.Renderer.Render(c, http.StatusOK, "admin/plans", map[string]any{"Plans": plans, "Currencies": currencies})
}

// AdminPlanForm shows create/edit for a plan.
func (app *App) AdminPlanForm(c *gin.Context) {
	var currencies []models.Currency
	app.DB.Order("id").Find(&currencies)
	plan := models.Plan{NoOfVCards: 1}
	feature := models.PlanFeature{}
	if id := paramID(c, "id"); id != 0 {
		if err := app.DB.Preload("Feature").First(&plan, id).Error; err != nil {
			app.Static404(c)
			return
		}
		if plan.Feature != nil {
			feature = *plan.Feature
		}
	}
	app.Renderer.Render(c, http.StatusOK, "admin/plan_form", map[string]any{
		"Plan": plan, "Feature": feature, "Currencies": currencies,
	})
}

// AdminPlanSave persists plan + features (plans CRUD of the original).
func (app *App) AdminPlanSave(c *gin.Context) {
	id := uintForm(c, "id")
	var plan models.Plan
	if id != 0 {
		if err := app.DB.First(&plan, id).Error; err != nil {
			app.Static404(c)
			return
		}
	} else {
		plan = models.Plan{}
	}
	plan.Name = c.PostForm("name")
	plan.Description = c.PostForm("description")
	plan.NoOfVCards = intFormOr(c, "no_of_vcards", 1)
	plan.CurrencyID = uintForm(c, "currency_id")
	plan.Price = floatFormOr(c, "price", 0)
	plan.Frequency = intFormOr(c, "frequency", 1)
	plan.TrialDays = intFormOr(c, "trial_days", 0)
	plan.IsDefault = intFromBool(c.PostForm("is_default"))
	plan.IsActive = parseBoolForm(formOr(c, "is_active", "1"))
	if err := app.DB.Save(&plan).Error; err != nil {
		setFlashError(c, "Could not save the plan.")
		c.Redirect(http.StatusFound, "/admin/plans")
		return
	}

	feature := models.PlanFeature{PlanID: plan.ID}
	app.DB.Where("plan_id = ?", plan.ID).First(&feature)
	feature.ProductsServices = parseBoolForm(c.PostForm("f_products"))
	feature.Testimonials = parseBoolForm(c.PostForm("f_testimonials"))
	feature.HideBranding = parseBoolForm(c.PostForm("f_branding"))
	feature.EnquiryForm = parseBoolForm(c.PostForm("f_enquiry"))
	feature.SocialLinks = parseBoolForm(c.PostForm("f_social"))
	feature.PasswordProtect = parseBoolForm(c.PostForm("f_password"))
	feature.CustomCSS = parseBoolForm(c.PostForm("f_css"))
	feature.CustomJS = parseBoolForm(c.PostForm("f_js"))
	feature.CustomFonts = parseBoolForm(c.PostForm("f_fonts"))
	feature.Gallery = parseBoolForm(c.PostForm("f_gallery"))
	feature.Appointments = parseBoolForm(c.PostForm("f_appointments"))
	feature.Analytics = parseBoolForm(c.PostForm("f_analytics"))
	feature.Blog = parseBoolForm(c.PostForm("f_blog"))
	feature.SEO = parseBoolForm(c.PostForm("f_seo"))
	if feature.ID == 0 {
		app.DB.Create(&feature)
	} else {
		app.DB.Save(&feature)
	}
	setFlashSuccess(c, "Plan saved.")
	c.Redirect(http.StatusFound, "/admin/plans")
}

// AdminPlanDelete removes a plan (its subscriptions keep their data).
func (app *App) AdminPlanDelete(c *gin.Context) {
	id := paramID(c, "id")
	var plan models.Plan
	if err := app.DB.First(&plan, id).Error; err != nil {
		app.Static404(c)
		return
	}
	var active int64
	app.DB.Model(&models.Subscription{}).Where("plan_id = ? AND status = ?", id, true).Count(&active)
	if active > 0 {
		setFlashError(c, "Cannot delete a plan with active subscriptions.")
		c.Redirect(http.StatusFound, "/admin/plans")
		return
	}
	app.DB.Where("plan_id = ?", id).Delete(&models.PlanFeature{})
	app.DB.Delete(&plan)
	setFlashSuccess(c, "Plan deleted.")
	c.Redirect(http.StatusFound, "/admin/plans")
}

// ---- Admin: transactions ---------------------------------------------------------

// AdminTransactions lists payment transactions.
func (app *App) AdminTransactions(c *gin.Context) {
	txs := []models.Transaction{}
	app.DB.Order("created_at DESC").Limit(200).Find(&txs)
	type txnView struct {
		models.Transaction
		PlanName string
		Email    string
	}
	views := []txnView{}
	for _, tx := range txs {
		v := txnView{Transaction: tx}
		var m struct {
			PlanName string `json:"plan_name"`
		}
		_ = json.Unmarshal([]byte(tx.Meta), &m)
		v.PlanName = m.PlanName
		var user models.User
		if err := app.DB.Where("tenant_id = ?", tx.TenantID).First(&user).Error; err == nil {
			v.Email = user.Email
		}
		views = append(views, v)
	}
	app.Renderer.Render(c, http.StatusOK, "admin/transactions", map[string]any{"Transactions": views})
}

// AdminTxApprove approves a pending (manual) transaction and activates the plan.
func (app *App) AdminTxApprove(c *gin.Context) {
	if _, err := app.Payments.AdminApprove(c.Param("txn")); err != nil {
		setFlashError(c, err.Error())
	} else {
		setFlashSuccess(c, "Transaction approved — subscription activated.")
	}
	c.Redirect(http.StatusFound, "/admin/transactions")
}

// AdminTxReject rejects a pending transaction.
func (app *App) AdminTxReject(c *gin.Context) {
	tx, err := app.Subs.PendingTransaction(c.Param("txn"))
	if err != nil {
		app.Static404(c)
		return
	}
	_ = app.Subs.RejectTransaction(tx)
	setFlashSuccess(c, "Transaction rejected.")
	c.Redirect(http.StatusFound, "/admin/transactions")
}

// ---- Admin: settings --------------------------------------------------------------

// AdminSettings renders the settings form (original settings controllers).
func (app *App) AdminSettings(c *gin.Context) {
	settings := map[string]string{}
	var rows []models.Setting
	app.DB.Find(&rows)
	for _, r := range rows {
		settings[r.Key] = r.Value
	}
	app.Renderer.Render(c, http.StatusOK, "admin/settings", map[string]any{"Settings": settings})
}

// AdminSettingsSave writes the key/value settings.
func (app *App) AdminSettingsSave(c *gin.Context) {
	keys := []string{
		"app_name", "footer_text", "currency", "allow_registration", "brand_color",
		"facebook_url", "twitter_url", "instagram_url", "linkedin_url",
		"stripe_enabled", "razorpay_enabled", "manual_enabled",
		"enable_affiliation", "affiliation_amount", "affiliation_amount_type",
		"paypal_enabled", "paystack_enabled", "flutterwave_enabled", "phonepe_enabled",
		"sslcommerz_enabled", "iyzico_enabled", "mercadopago_enabled", "payfast_enabled",
	}
	for _, key := range keys {
		val := c.PostForm(key)
		if isBoolSetting(key) {
			val = strconv.Itoa(intFromBool(val))
		}
		var s models.Setting
		if err := app.DB.Where("key = ?", key).First(&s).Error; err != nil {
			s = models.Setting{Key: key}
		}
		s.Value = val
		if err := app.DB.Save(&s).Error; err != nil {
			continue
		}
	}
	setFlashSuccess(c, "Settings saved.")
	c.Redirect(http.StatusFound, "/admin/settings")
}

func intFromBool(v string) int {
	if parseBoolForm(v) {
		return 1
	}
	return 0
}

func floatFormOr(c *gin.Context, key string, fallback float64) float64 {
	if f, err := strconv.ParseFloat(c.PostForm(key), 64); err == nil {
		return f
	}
	return fallback
}

func slugifyOr(slug, title string) string {
	if s := utils.Slugify(slug); s != "card" && s != "" {
		return s
	}
	return utils.Slugify(title)
}

func isBoolSetting(key string) bool {
	switch key {
	case "allow_registration", "stripe_enabled", "razorpay_enabled", "manual_enabled":
		return true
	}
	return false
}

// ---- Admin: CMS -------------------------------------------------------------------

// AdminCMS renders one CMS section (sliders, features, faqs, testimonials, blogs, pages).
func (app *App) AdminCMS(c *gin.Context) {
	section := c.Param("section")
	data := map[string]any{"Section": section}
	switch section {
	case "sliders":
		var items []models.FrontSlider
		app.DB.Order("id").Find(&items)
		data["Items"] = items
	case "features":
		var items []models.FrontFeature
		app.DB.Order("id").Find(&items)
		data["Items"] = items
	case "faqs":
		var items []models.FrontFAQ
		app.DB.Order("id").Find(&items)
		data["Items"] = items
	case "testimonials":
		var items []models.FrontTestimonial
		app.DB.Order("id").Find(&items)
		data["Items"] = items
	case "blogs":
		var items []models.Blog
		app.DB.Order("id DESC").Find(&items)
		data["Items"] = items
	case "pages":
		var items []models.CustomPage
		app.DB.Order("id").Find(&items)
		data["Items"] = items
	default:
		app.Static404(c)
		return
	}
	app.Renderer.Render(c, http.StatusOK, "admin/cms", data)
}

// AdminCMSSave creates or updates one CMS item.
func (app *App) AdminCMSSave(c *gin.Context) {
	section := c.Param("section")
	id := uintForm(c, "id")
	switch section {
	case "sliders":
		item := models.FrontSlider{
			Title: c.PostForm("title"), SubTitle: c.PostForm("sub_title"),
			BtnText: c.PostForm("btn_text"), BtnLink: c.PostForm("btn_link"),
			IsActive: parseBoolForm(formOr(c, "is_active", "1")),
		}
		if id != 0 {
			app.DB.Model(&models.FrontSlider{}).Where("id = ?", id).Updates(map[string]any{
				"title": item.Title, "sub_title": item.SubTitle, "btn_text": item.BtnText,
				"btn_link": item.BtnLink, "is_active": item.IsActive,
			})
		} else if item.Title != "" {
			app.DB.Create(&item)
		}
		if path, err := saveUpload(c, "image", app.Cfg.UploadDir); err == nil && path != "" && id != 0 {
			app.DB.Model(&models.FrontSlider{}).Where("id = ?", id).Update("image_url", path)
		}
	case "features":
		item := models.FrontFeature{
			Title: c.PostForm("title"), Description: c.PostForm("description"),
			Icon: c.PostForm("icon"), IsActive: parseBoolForm(formOr(c, "is_active", "1")),
		}
		if id != 0 {
			app.DB.Model(&models.FrontFeature{}).Where("id = ?", id).Updates(map[string]any{
				"title": item.Title, "description": item.Description, "icon": item.Icon, "is_active": item.IsActive,
			})
		} else if item.Title != "" {
			app.DB.Create(&item)
		}
	case "faqs":
		item := models.FrontFAQ{
			Question: c.PostForm("question"), Answer: c.PostForm("answer"),
			IsActive: parseBoolForm(formOr(c, "is_active", "1")),
		}
		if id != 0 {
			app.DB.Model(&models.FrontFAQ{}).Where("id = ?", id).Updates(map[string]any{
				"question": item.Question, "answer": item.Answer, "is_active": item.IsActive,
			})
		} else if item.Question != "" {
			app.DB.Create(&item)
		}
	case "testimonials":
		item := models.FrontTestimonial{
			Name: c.PostForm("name"), Position: c.PostForm("position"),
			Description: c.PostForm("description"),
			IsActive:    parseBoolForm(formOr(c, "is_active", "1")),
		}
		if id != 0 {
			app.DB.Model(&models.FrontTestimonial{}).Where("id = ?", id).Updates(map[string]any{
				"name": item.Name, "position": item.Position, "description": item.Description, "is_active": item.IsActive,
			})
		} else if item.Name != "" {
			app.DB.Create(&item)
		}
	case "blogs":
		item := models.Blog{
			Title: c.PostForm("title"), Slug: slugifyOr(c.PostForm("slug"), c.PostForm("title")),
			Description: c.PostForm("description"),
			IsActive:    parseBoolForm(formOr(c, "is_active", "1")),
		}
		if id != 0 {
			app.DB.Model(&models.Blog{}).Where("id = ?", id).Updates(map[string]any{
				"title": item.Title, "slug": item.Slug, "description": item.Description, "is_active": item.IsActive,
			})
		} else if item.Title != "" {
			app.DB.Create(&item)
		}
	case "pages":
		item := models.CustomPage{
			Title: c.PostForm("title"), Slug: slugifyOr(c.PostForm("slug"), c.PostForm("title")),
			Content:  c.PostForm("content"),
			IsActive: parseBoolForm(formOr(c, "is_active", "1")),
		}
		if id != 0 {
			app.DB.Model(&models.CustomPage{}).Where("id = ?", id).Updates(map[string]any{
				"title": item.Title, "slug": item.Slug, "content": item.Content, "is_active": item.IsActive,
			})
		} else if item.Title != "" {
			app.DB.Create(&item)
		}
	default:
		app.Static404(c)
		return
	}
	setFlashSuccess(c, "Saved.")
	c.Redirect(http.StatusFound, "/admin/cms/"+section)
}

// AdminCMSDelete removes one CMS item.
func (app *App) AdminCMSDelete(c *gin.Context) {
	section := c.Param("section")
	id := paramID(c, "id")
	switch section {
	case "sliders":
		app.DB.Delete(&models.FrontSlider{}, id)
	case "features":
		app.DB.Delete(&models.FrontFeature{}, id)
	case "faqs":
		app.DB.Delete(&models.FrontFAQ{}, id)
	case "testimonials":
		app.DB.Delete(&models.FrontTestimonial{}, id)
	case "blogs":
		app.DB.Delete(&models.Blog{}, id)
	case "pages":
		app.DB.Delete(&models.CustomPage{}, id)
	default:
		app.Static404(c)
		return
	}
	setFlashSuccess(c, "Deleted.")
	c.Redirect(http.StatusFound, "/admin/cms/"+section)
}

// ---- Admin: contact enquiries ------------------------------------------------------

// AdminEnquiries lists contact-us submissions.
func (app *App) AdminEnquiries(c *gin.Context) {
	var items []models.ContactMessage
	app.DB.Order("created_at DESC").Limit(200).Find(&items)
	app.Renderer.Render(c, http.StatusOK, "admin/enquiries", map[string]any{"Items": items})
}

// AdminEnquiryRead marks a message read.
func (app *App) AdminEnquiryRead(c *gin.Context) {
	app.DB.Model(&models.ContactMessage{}).Where("id = ?", paramID(c, "id")).Update("is_read", true)
	c.Redirect(http.StatusFound, "/admin/enquiries")
}

// AdminEnquiryDelete removes a message.
func (app *App) AdminEnquiryDelete(c *gin.Context) {
	app.DB.Delete(&models.ContactMessage{}, paramID(c, "id"))
	setFlashSuccess(c, "Message deleted.")
	c.Redirect(http.StatusFound, "/admin/enquiries")
}
