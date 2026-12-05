package http

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/mrmhthegreat/vcards-go/internal/models"
	"github.com/mrmhthegreat/vcards-go/internal/services"
)

// sectionContext loads a card for a section page and guards plan features.
func (app *App) sectionContext(c *gin.Context, feature string) (*models.Vcard, bool) {
	card, err := ownerOfCard(c, app, paramID(c, "id"))
	if err != nil {
		app.Static404(c)
		return nil, false
	}
	u := CtxUser(c)
	allowed := app.Cards.FeatureAllowed(u, feature)
	if feature != "" && !allowed {
		setFlashError(c, "Your plan does not include this feature. Upgrade to unlock it.")
		c.Redirect(http.StatusFound, "/pricing")
		return nil, false
	}
	return card, true
}

// sectionData is the shared template payload for section pages.
func sectionPayload(card *models.Vcard) payloadMap {
	return payloadMap{"Card": card, "Sections": cardSections(card.ID)}
}

// ---- services (VcardServiceController) ------------------------------------

func (app *App) SectionServices(c *gin.Context) {
	card, ok := app.sectionContext(c, "products_services")
	if !ok {
		return
	}
	var items []models.VcardService
	app.DB.Where("vcard_id = ?", card.ID).Order("id DESC").Find(&items)
	app.Renderer.Render(c, http.StatusOK, "dashboard/section_services", sectionPayload(card).merge("Items", items))
}

func (app *App) SaveService(c *gin.Context) {
	card, ok := app.sectionContext(c, "products_services")
	if !ok {
		return
	}
	item := models.VcardService{
		VcardID:     card.ID,
		Name:        strings.TrimSpace(c.PostForm("name")),
		Description: strings.TrimSpace(c.PostForm("description")),
		ServiceURL:  services.SafeQueryURL(c.PostForm("service_url")),
	}
	if item.Name == "" {
		setFlashError(c, "Service name is required.")
		c.Redirect(http.StatusFound, "/dashboard/cards/"+strconv.Itoa(int(card.ID))+"/services")
		return
	}
	if id := uintForm(c, "id"); id != 0 {
		item.ID = id
		app.DB.Model(&models.VcardService{}).Where("id = ? AND vcard_id = ?", id, card.ID).
			Updates(map[string]any{"name": item.Name, "description": item.Description, "service_url": item.ServiceURL})
	} else {
		app.DB.Create(&item)
	}
	setFlashSuccess(c, "Service saved.")
	c.Redirect(http.StatusFound, "/dashboard/cards/"+strconv.Itoa(int(card.ID))+"/services")
}

func (app *App) DeleteService(c *gin.Context) {
	card, ok := app.sectionContext(c, "products_services")
	if !ok {
		return
	}
	app.DB.Where("id = ? AND vcard_id = ?", paramID(c, "sid"), card.ID).Delete(&models.VcardService{})
	setFlashSuccess(c, "Service deleted.")
	c.Redirect(http.StatusFound, "/dashboard/cards/"+strconv.Itoa(int(card.ID))+"/services")
}

// ---- products (ProductController) ------------------------------------------

func (app *App) SectionProducts(c *gin.Context) {
	card, ok := app.sectionContext(c, "products_services")
	if !ok {
		return
	}
	var items []models.Product
	var categories []models.ProductCategory
	app.DB.Where("vcard_id = ?", card.ID).Order("id DESC").Find(&items)
	app.DB.Where("vcard_id = ?", card.ID).Order("id").Find(&categories)
	var currencies []models.Currency
	app.DB.Order("id").Find(&currencies)
	app.Renderer.Render(c, http.StatusOK, "dashboard/section_products", sectionPayload(card).
		merge("Items", items).merge("Categories", categories).merge("Currencies", currencies))
}

func (app *App) SaveProduct(c *gin.Context) {
	card, ok := app.sectionContext(c, "products_services")
	if !ok {
		return
	}
	item := models.Product{
		VcardID:     card.ID,
		CategoryID:  uintForm(c, "category_id"),
		CurrencyID:  uintForm(c, "currency_id"),
		Name:        strings.TrimSpace(c.PostForm("name")),
		Price:       strings.TrimSpace(c.PostForm("price")),
		Description: strings.TrimSpace(c.PostForm("description")),
		ProductURL:  services.SafeQueryURL(c.PostForm("product_url")),
		IsAvailable: parseBoolForm(formOr(c, "is_available", "1")),
	}
	if item.Name == "" {
		setFlashError(c, "Product name is required.")
		c.Redirect(http.StatusFound, "/dashboard/cards/"+strconv.Itoa(int(card.ID))+"/products")
		return
	}
	if id := uintForm(c, "id"); id != 0 {
		app.DB.Model(&models.Product{}).Where("id = ? AND vcard_id = ?", id, card.ID).Updates(map[string]any{
			"category_id": item.CategoryID, "currency_id": item.CurrencyID, "name": item.Name,
			"price": item.Price, "description": item.Description, "product_url": item.ProductURL,
			"is_available": item.IsAvailable,
		})
		item.ID = id
	} else {
		app.DB.Create(&item)
	}
	if path, err := saveUpload(c, "image", app.Cfg.UploadDir); err == nil && path != "" {
		app.DB.Model(&models.Product{}).Where("id = ?", item.ID).Update("image_url", path)
	}
	setFlashSuccess(c, "Product saved.")
	c.Redirect(http.StatusFound, "/dashboard/cards/"+strconv.Itoa(int(card.ID))+"/products")
}

func (app *App) DeleteProduct(c *gin.Context) {
	card, ok := app.sectionContext(c, "products_services")
	if !ok {
		return
	}
	app.DB.Where("id = ? AND vcard_id = ?", paramID(c, "pid"), card.ID).Delete(&models.Product{})
	setFlashSuccess(c, "Product deleted.")
	c.Redirect(http.StatusFound, "/dashboard/cards/"+strconv.Itoa(int(card.ID))+"/products")
}

// ---- gallery (GalleryController) -------------------------------------------

func (app *App) SectionGallery(c *gin.Context) {
	card, ok := app.sectionContext(c, "gallery")
	if !ok {
		return
	}
	var items []models.GalleryImage
	var categories []models.GalleryCategory
	app.DB.Where("vcard_id = ?", card.ID).Order("id DESC").Find(&items)
	app.DB.Where("vcard_id = ?", card.ID).Order("id").Find(&categories)
	app.Renderer.Render(c, http.StatusOK, "dashboard/section_gallery", sectionPayload(card).
		merge("Items", items).merge("Categories", categories))
}

func (app *App) SaveGalleryImage(c *gin.Context) {
	card, ok := app.sectionContext(c, "gallery")
	if !ok {
		return
	}
	typ := formOr(c, "type", "image")
	item := models.GalleryImage{
		VcardID:    card.ID,
		CategoryID: uintForm(c, "category_id"),
		Type:       typ,
		Link:       services.SafeQueryURL(c.PostForm("link")),
	}
	if typ == "image" {
		path, err := saveUpload(c, "image", app.Cfg.UploadDir)
		if err != nil || path == "" {
			setFlashError(c, "Please choose a valid image (max 8 MB).")
			c.Redirect(http.StatusFound, "/dashboard/cards/"+strconv.Itoa(int(card.ID))+"/gallery")
			return
		}
		item.ImageURL = path
	} else if item.Link == "" {
		setFlashError(c, "Please provide a link.")
		c.Redirect(http.StatusFound, "/dashboard/cards/"+strconv.Itoa(int(card.ID))+"/gallery")
		return
	}
	if newCat := strings.TrimSpace(c.PostForm("new_category")); newCat != "" {
		cat := models.GalleryCategory{VcardID: card.ID, Name: newCat}
		if err := app.DB.Create(&cat).Error; err == nil {
			item.CategoryID = cat.ID
		}
	}
	app.DB.Create(&item)
	setFlashSuccess(c, "Added to gallery.")
	c.Redirect(http.StatusFound, "/dashboard/cards/"+strconv.Itoa(int(card.ID))+"/gallery")
}

func (app *App) DeleteGalleryImage(c *gin.Context) {
	card, ok := app.sectionContext(c, "gallery")
	if !ok {
		return
	}
	app.DB.Where("id = ? AND vcard_id = ?", paramID(c, "gid"), card.ID).Delete(&models.GalleryImage{})
	setFlashSuccess(c, "Image removed.")
	c.Redirect(http.StatusFound, "/dashboard/cards/"+strconv.Itoa(int(card.ID))+"/gallery")
}

// ---- blogs (VcardBlogsController) -------------------------------------------

func (app *App) SectionBlogs(c *gin.Context) {
	card, ok := app.sectionContext(c, "blog")
	if !ok {
		return
	}
	var items []models.VcardBlog
	app.DB.Where("vcard_id = ?", card.ID).Order("id DESC").Find(&items)
	app.Renderer.Render(c, http.StatusOK, "dashboard/section_blogs", sectionPayload(card).merge("Items", items))
}

func (app *App) SaveBlog(c *gin.Context) {
	card, ok := app.sectionContext(c, "blog")
	if !ok {
		return
	}
	item := models.VcardBlog{
		VcardID:     card.ID,
		Title:       strings.TrimSpace(c.PostForm("title")),
		Description: strings.TrimSpace(c.PostForm("description")),
	}
	if item.Title == "" {
		setFlashError(c, "Post title is required.")
		c.Redirect(http.StatusFound, "/dashboard/cards/"+strconv.Itoa(int(card.ID))+"/blogs")
		return
	}
	if id := uintForm(c, "id"); id != 0 {
		app.DB.Model(&models.VcardBlog{}).Where("id = ? AND vcard_id = ?", id, card.ID).
			Updates(map[string]any{"title": item.Title, "description": item.Description})
		item.ID = id
	} else {
		app.DB.Create(&item)
	}
	if path, err := saveUpload(c, "image", app.Cfg.UploadDir); err == nil && path != "" {
		app.DB.Model(&models.VcardBlog{}).Where("id = ?", item.ID).Update("image_url", path)
	}
	setFlashSuccess(c, "Post saved.")
	c.Redirect(http.StatusFound, "/dashboard/cards/"+strconv.Itoa(int(card.ID))+"/blogs")
}

func (app *App) DeleteBlog(c *gin.Context) {
	card, ok := app.sectionContext(c, "blog")
	if !ok {
		return
	}
	app.DB.Where("id = ? AND vcard_id = ?", paramID(c, "bid"), card.ID).Delete(&models.VcardBlog{})
	setFlashSuccess(c, "Post deleted.")
	c.Redirect(http.StatusFound, "/dashboard/cards/"+strconv.Itoa(int(card.ID))+"/blogs")
}

// ---- testimonials (TestimonialController) -----------------------------------

func (app *App) SectionTestimonials(c *gin.Context) {
	card, ok := app.sectionContext(c, "testimonials")
	if !ok {
		return
	}
	var items []models.Testimonial
	app.DB.Where("vcard_id = ?", card.ID).Order("id DESC").Find(&items)
	app.Renderer.Render(c, http.StatusOK, "dashboard/section_testimonials", sectionPayload(card).merge("Items", items))
}

func (app *App) SaveTestimonial(c *gin.Context) {
	card, ok := app.sectionContext(c, "testimonials")
	if !ok {
		return
	}
	item := models.Testimonial{
		VcardID:     card.ID,
		Name:        strings.TrimSpace(c.PostForm("name")),
		Description: strings.TrimSpace(c.PostForm("description")),
		Rating:      intFormOr(c, "rating", 5),
	}
	if item.Name == "" || item.Description == "" {
		setFlashError(c, "Name and testimonial text are required.")
		c.Redirect(http.StatusFound, "/dashboard/cards/"+strconv.Itoa(int(card.ID))+"/testimonials")
		return
	}
	if id := uintForm(c, "id"); id != 0 {
		app.DB.Model(&models.Testimonial{}).Where("id = ? AND vcard_id = ?", id, card.ID).
			Updates(map[string]any{"name": item.Name, "description": item.Description, "rating": item.Rating})
		item.ID = id
	} else {
		app.DB.Create(&item)
	}
	if path, err := saveUpload(c, "image", app.Cfg.UploadDir); err == nil && path != "" {
		app.DB.Model(&models.Testimonial{}).Where("id = ?", item.ID).Update("image_url", path)
	}
	setFlashSuccess(c, "Testimonial saved.")
	c.Redirect(http.StatusFound, "/dashboard/cards/"+strconv.Itoa(int(card.ID))+"/testimonials")
}

func (app *App) DeleteTestimonial(c *gin.Context) {
	card, ok := app.sectionContext(c, "testimonials")
	if !ok {
		return
	}
	app.DB.Where("id = ? AND vcard_id = ?", paramID(c, "tid"), card.ID).Delete(&models.Testimonial{})
	setFlashSuccess(c, "Testimonial deleted.")
	c.Redirect(http.StatusFound, "/dashboard/cards/"+strconv.Itoa(int(card.ID))+"/testimonials")
}

// ---- custom links (CustomLinkController) -------------------------------------

func (app *App) SectionLinks(c *gin.Context) {
	card, ok := app.sectionContext(c, "")
	if !ok {
		return
	}
	var items []models.CustomLink
	app.DB.Where("vcard_id = ?", card.ID).Order("id DESC").Find(&items)
	app.Renderer.Render(c, http.StatusOK, "dashboard/section_links", sectionPayload(card).merge("Items", items))
}

func (app *App) SaveLink(c *gin.Context) {
	card, ok := app.sectionContext(c, "")
	if !ok {
		return
	}
	item := models.CustomLink{
		VcardID:      card.ID,
		Title:        strings.TrimSpace(c.PostForm("title")),
		URL:          services.SafeQueryURL(c.PostForm("url")),
		ShowAsButton: parseBoolForm(c.PostForm("show_as_button")),
		OpenNewTab:   parseBoolForm(formOr(c, "open_new_tab", "1")),
	}
	if item.Title == "" || item.URL == "" {
		setFlashError(c, "Title and URL are required.")
		c.Redirect(http.StatusFound, "/dashboard/cards/"+strconv.Itoa(int(card.ID))+"/links")
		return
	}
	if id := uintForm(c, "id"); id != 0 {
		app.DB.Model(&models.CustomLink{}).Where("id = ? AND vcard_id = ?", id, card.ID).Updates(map[string]any{
			"title": item.Title, "url": item.URL, "show_as_button": item.ShowAsButton, "open_new_tab": item.OpenNewTab,
		})
	} else {
		app.DB.Create(&item)
	}
	setFlashSuccess(c, "Link saved.")
	c.Redirect(http.StatusFound, "/dashboard/cards/"+strconv.Itoa(int(card.ID))+"/links")
}

func (app *App) DeleteLink(c *gin.Context) {
	card, ok := app.sectionContext(c, "")
	if !ok {
		return
	}
	app.DB.Where("id = ? AND vcard_id = ?", paramID(c, "lid"), card.ID).Delete(&models.CustomLink{})
	setFlashSuccess(c, "Link deleted.")
	c.Redirect(http.StatusFound, "/dashboard/cards/"+strconv.Itoa(int(card.ID))+"/links")
}

// ---- social links (SocialIconController) --------------------------------------

func (app *App) SectionSocial(c *gin.Context) {
	card, ok := app.sectionContext(c, "social_links")
	if !ok {
		return
	}
	var social models.SocialLink
	if err := app.DB.Where("vcard_id = ?", card.ID).First(&social).Error; err != nil {
		social = models.SocialLink{VcardID: card.ID}
		app.DB.Create(&social)
	}
	app.Renderer.Render(c, http.StatusOK, "dashboard/section_social", sectionPayload(card).merge("Social", social))
}

func (app *App) SaveSocial(c *gin.Context) {
	card, ok := app.sectionContext(c, "social_links")
	if !ok {
		return
	}
	var social models.SocialLink
	if err := app.DB.Where("vcard_id = ?", card.ID).First(&social).Error; err != nil {
		social = models.SocialLink{VcardID: card.ID}
	}
	social.Website = services.SafeQueryURL(c.PostForm("website"))
	social.Facebook = services.SafeQueryURL(c.PostForm("facebook"))
	social.Twitter = services.SafeQueryURL(c.PostForm("twitter"))
	social.Instagram = services.SafeQueryURL(c.PostForm("instagram"))
	social.LinkedIn = services.SafeQueryURL(c.PostForm("linkedin"))
	social.Youtube = services.SafeQueryURL(c.PostForm("youtube"))
	social.WhatsApp = services.SafeQueryURL(c.PostForm("whatsapp"))
	social.Pinterest = services.SafeQueryURL(c.PostForm("pinterest"))
	social.Reddit = services.SafeQueryURL(c.PostForm("reddit"))
	social.Tumblr = services.SafeQueryURL(c.PostForm("tumblr"))
	app.DB.Save(&social)
	setFlashSuccess(c, "Social links saved.")
	c.Redirect(http.StatusFound, "/dashboard/cards/"+strconv.Itoa(int(card.ID))+"/social")
}

// ---- business hours (BusinessHourController) -----------------------------------

func (app *App) SectionHours(c *gin.Context) {
	card, ok := app.sectionContext(c, "")
	if !ok {
		return
	}
	hours := [7]models.BusinessHour{}
	for i := range hours {
		hours[i].DayOfWeek = i
	}
	var existing []models.BusinessHour
	app.DB.Where("vcard_id = ?", card.ID).Find(&existing)
	for _, h := range existing {
		if h.DayOfWeek >= 0 && h.DayOfWeek < 7 {
			hours[h.DayOfWeek] = h
		}
	}
	app.Renderer.Render(c, http.StatusOK, "dashboard/section_hours", sectionPayload(card).merge("Hours", hours[:]))
}

func (app *App) SaveHours(c *gin.Context) {
	card, ok := app.sectionContext(c, "")
	if !ok {
		return
	}
	app.DB.Where("vcard_id = ?", card.ID).Delete(&models.BusinessHour{})
	for day := 0; day < 7; day++ {
		if !parseBoolForm(c.PostForm("enabled_" + strconv.Itoa(day))) {
			continue
		}
		start := strings.TrimSpace(c.PostForm("start_" + strconv.Itoa(day)))
		end := strings.TrimSpace(c.PostForm("end_" + strconv.Itoa(day)))
		if start == "" || end == "" {
			continue
		}
		hour := models.BusinessHour{VcardID: card.ID, DayOfWeek: day, StartTime: start, EndTime: end}
		app.DB.Create(&hour)
	}
	setFlashSuccess(c, "Business hours saved.")
	c.Redirect(http.StatusFound, "/dashboard/cards/"+strconv.Itoa(int(card.ID))+"/hours")
}

// ---- enquiries (EnquiryController) ----------------------------------------------

func (app *App) SectionEnquiries(c *gin.Context) {
	card, ok := app.sectionContext(c, "enquiry_form")
	if !ok {
		return
	}
	var items []models.Enquiry
	app.DB.Where("vcard_id = ?", card.ID).Order("id DESC").Find(&items)
	app.Renderer.Render(c, http.StatusOK, "dashboard/section_enquiries", sectionPayload(card).merge("Items", items))
}

func (app *App) DeleteEnquiry(c *gin.Context) {
	card, ok := app.sectionContext(c, "enquiry_form")
	if !ok {
		return
	}
	app.DB.Where("id = ? AND vcard_id = ?", paramID(c, "eid"), card.ID).Delete(&models.Enquiry{})
	setFlashSuccess(c, "Enquiry deleted.")
	c.Redirect(http.StatusFound, "/dashboard/cards/"+strconv.Itoa(int(card.ID))+"/enquiries")
}

// ---- analytics & QR ---------------------------------------------------------------

func (app *App) CardAnalytics(c *gin.Context) {
	card, ok := app.sectionContext(c, "analytics")
	if !ok {
		return
	}
	summary := app.Analytics.SummaryForCard(card.ID)
	maxViews := int64(1)
	for _, p := range summary.Daily {
		if p.Views > maxViews {
			maxViews = p.Views
		}
	}
	app.Renderer.Render(c, http.StatusOK, "dashboard/card_analytics", sectionPayload(card).
		merge("Summary", summary).merge("MaxViews", maxViews))
}

func (app *App) CardQRPage(c *gin.Context) {
	card, ok := app.sectionContext(c, "")
	if !ok {
		return
	}
	app.Renderer.Render(c, http.StatusOK, "dashboard/card_qr", sectionPayload(card).
		merge("PublicURL", app.Cfg.AppURL+"/"+card.URLAlias))
}

func intFormOr(c *gin.Context, key string, fallback int) int {
	n, err := strconv.Atoi(c.PostForm(key))
	if err != nil || n < 0 {
		return fallback
	}
	return n
}

// merge is a tiny helper for building template payloads.
type payloadMap map[string]any

func (p payloadMap) merge(key string, value any) payloadMap {
	p[key] = value
	return p
}
