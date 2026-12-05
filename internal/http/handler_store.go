package http

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/mrmhthegreat/vcards-go/internal/models"
	"github.com/mrmhthegreat/vcards-go/internal/services"
	"github.com/mrmhthegreat/vcards-go/internal/utils"
)

// storeSlugRe mirrors the alias rules of cards.
var storeSlugRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,60}$`)

// storeOf loads a store owned by the current user.
func storeOf(c *gin.Context, app *App, id uint) (*models.WhatsAppStore, error) {
	u := CtxUser(c)
	var store models.WhatsAppStore
	q := app.DB
	if !u.IsSuperAdmin() {
		q = q.Where("tenant_id = ?", u.TenantID)
	}
	if err := q.First(&store, id).Error; err != nil {
		return nil, err
	}
	return &store, nil
}

// ---------------------------------------------------------------------------
// Dashboard (original WhatsAppStoreController)
// ---------------------------------------------------------------------------

// StoresList shows the user's WhatsApp stores (one per tenant, like the
// original which scopes stores to tenants).
func (app *App) StoresList(c *gin.Context) {
	u := CtxUser(c)
	var stores []models.WhatsAppStore
	app.DB.Where("tenant_id = ?", u.TenantID).Order("id DESC").Find(&stores)
	allowed := app.Cards.FeatureAllowed(u, "whatsapp_store")
	app.Renderer.Render(c, http.StatusOK, "dashboard/stores", payloadMap{
		"Stores": stores, "Allowed": allowed,
	})
}

// StoreCreateForm renders the store builder.
func (app *App) StoreCreateForm(c *gin.Context) {
	u := CtxUser(c)
	if !app.Cards.FeatureAllowed(u, "whatsapp_store") {
		setFlashError(c, "Your plan does not include the WhatsApp store. Upgrade to unlock it.")
		c.Redirect(http.StatusFound, "/pricing")
		return
	}
	app.Renderer.Render(c, http.StatusOK, "dashboard/store_form", payloadMap{
		"Store": &models.WhatsAppStore{}, "Templates": models.StoreTemplateNames,
	})
}

// StoreCreate stores a new store.
func (app *App) StoreCreate(c *gin.Context) {
	u := CtxUser(c)
	if !app.Cards.FeatureAllowed(u, "whatsapp_store") {
		c.Redirect(http.StatusFound, "/pricing")
		return
	}
	store := storeFromForm(c)
	store.TenantID = u.TenantID
	store.URLAlias = strings.ToLower(strings.TrimSpace(c.PostForm("url_alias")))
	if !storeSlugRe.MatchString(store.URLAlias) || utils.IsReservedAlias(store.URLAlias) {
		setFlashError(c, "Invalid or reserved store address.")
		c.Redirect(http.StatusFound, "/dashboard/store/create")
		return
	}
	var dupe int64
	app.DB.Model(&models.WhatsAppStore{}).Where("url_alias = ?", store.URLAlias).Count(&dupe)
	var cardDupe int64
	app.DB.Model(&models.Vcard{}).Where("url_alias = ?", store.URLAlias).Count(&cardDupe)
	if dupe > 0 || cardDupe > 0 {
		setFlashError(c, "That address is already taken.")
		c.Redirect(http.StatusFound, "/dashboard/store/create")
		return
	}
	if store.StoreName == "" || store.WhatsAppNo == "" {
		setFlashError(c, "Store name and WhatsApp number are required.")
		c.Redirect(http.StatusFound, "/dashboard/store/create")
		return
	}
	store.Status = true
	if err := app.DB.Create(store).Error; err != nil {
		setFlashError(c, "Could not create the store.")
		c.Redirect(http.StatusFound, "/dashboard/store/create")
		return
	}
	setFlashSuccess(c, "Store created! Add your products next.")
	c.Redirect(http.StatusFound, "/dashboard/store/"+strconv.Itoa(int(store.ID))+"/products")
}

// StoreEditForm shows the store settings.
func (app *App) StoreEditForm(c *gin.Context) {
	store, err := storeOf(c, app, paramID(c, "id"))
	if err != nil {
		app.Static404(c)
		return
	}
	app.Renderer.Render(c, http.StatusOK, "dashboard/store_form", payloadMap{
		"Store": store, "Templates": models.StoreTemplateNames,
	})
}

// StoreUpdate saves store settings.
func (app *App) StoreUpdate(c *gin.Context) {
	store, err := storeOf(c, app, paramID(c, "id"))
	if err != nil {
		app.Static404(c)
		return
	}
	updated := storeFromForm(c)
	updated.ID = store.ID
	app.DB.Model(store).Updates(map[string]any{
		"store_name": updated.StoreName, "whatsapp_no": updated.WhatsAppNo,
		"region_code": updated.RegionCode, "template_id": updated.TemplateID,
		"description": updated.Description, "banner_url": updated.BannerURL, "logo_url": updated.LogoURL,
	})
	setFlashSuccess(c, "Store updated.")
	c.Redirect(http.StatusFound, "/dashboard/store/"+strconv.Itoa(int(store.ID)))
}

// StoreToggle flips store visibility.
func (app *App) StoreToggle(c *gin.Context) {
	store, err := storeOf(c, app, paramID(c, "id"))
	if err != nil {
		app.Static404(c)
		return
	}
	app.DB.Model(store).Update("status", !store.Status)
	setFlashSuccess(c, "Store visibility updated.")
	c.Redirect(http.StatusFound, "/dashboard/store")
}

// StoreDelete removes a store and its products.
func (app *App) StoreDelete(c *gin.Context) {
	store, err := storeOf(c, app, paramID(c, "id"))
	if err != nil {
		app.Static404(c)
		return
	}
	app.DB.Delete(store)
	setFlashSuccess(c, "Store deleted.")
	c.Redirect(http.StatusFound, "/dashboard/store")
}

// StoreProducts manages the catalog.
func (app *App) StoreProducts(c *gin.Context) {
	store, err := storeOf(c, app, paramID(c, "id"))
	if err != nil {
		app.Static404(c)
		return
	}
	var products []models.StoreProduct
	app.DB.Where("whats_app_store_id = ?", store.ID).Order("id DESC").Find(&products)
	var categories []models.StoreCategory
	app.DB.Where("store_id = ?", store.ID).Order("name").Find(&categories)
	app.Renderer.Render(c, http.StatusOK, "dashboard/store_products", payloadMap{
		"Store": store, "Products": products, "Categories": categories,
	})
}

// StoreSaveProduct creates/updates a product.
func (app *App) StoreSaveProduct(c *gin.Context) {
	store, err := storeOf(c, app, paramID(c, "id"))
	if err != nil {
		app.Static404(c)
		return
	}
	p := models.StoreProduct{
		Name:            strings.TrimSpace(c.PostForm("name")),
		Description:     strings.TrimSpace(c.PostForm("description")),
		ImageURL:        strings.TrimSpace(c.PostForm("image_url")),
		WhatsAppStoreID: store.ID,
	}
	if v, err := strconv.Atoi(c.PostForm("category_id")); err == nil {
		p.CategoryID = uint(v)
	}
	p.NetPrice, _ = strconv.ParseFloat(c.PostForm("net_price"), 64)
	p.SellingPrice, _ = strconv.ParseFloat(c.PostForm("selling_price"), 64)
	p.IsAvailable = c.PostForm("is_available") == "1"
	if p.Name == "" {
		setFlashError(c, "Product name is required.")
		c.Redirect(http.StatusFound, "/dashboard/store/"+strconv.Itoa(int(store.ID))+"/products")
		return
	}
	if id := paramID(c, "pid"); id != 0 {
		p.ID = id
		app.DB.Updates(&p)
	} else {
		app.DB.Create(&p)
	}
	setFlashSuccess(c, "Product saved.")
	c.Redirect(http.StatusFound, "/dashboard/store/"+strconv.Itoa(int(store.ID))+"/products")
}

// StoreDeleteProduct removes a product.
func (app *App) StoreDeleteProduct(c *gin.Context) {
	store, err := storeOf(c, app, paramID(c, "id"))
	if err != nil {
		app.Static404(c)
		return
	}
	app.DB.Where("whats_app_store_id = ?", store.ID).Delete(&models.StoreProduct{}, paramID(c, "pid"))
	setFlashSuccess(c, "Product removed.")
	c.Redirect(http.StatusFound, "/dashboard/store/"+strconv.Itoa(int(store.ID))+"/products")
}

// StoreCategories manages product categories.
func (app *App) StoreCategories(c *gin.Context) {
	store, err := storeOf(c, app, paramID(c, "id"))
	if err != nil {
		app.Static404(c)
		return
	}
	var categories []models.StoreCategory
	app.DB.Where("store_id = ?", store.ID).Order("name").Find(&categories)
	app.Renderer.Render(c, http.StatusOK, "dashboard/store_categories", payloadMap{
		"Store": store, "Categories": categories,
	})
}

// StoreSaveCategory creates a category.
func (app *App) StoreSaveCategory(c *gin.Context) {
	store, err := storeOf(c, app, paramID(c, "id"))
	if err != nil {
		app.Static404(c)
		return
	}
	name := strings.TrimSpace(c.PostForm("name"))
	if name != "" {
		app.DB.Create(&models.StoreCategory{StoreID: store.ID, Name: name})
	}
	setFlashSuccess(c, "Category saved.")
	c.Redirect(http.StatusFound, "/dashboard/store/"+strconv.Itoa(int(store.ID))+"/categories")
}

// StoreDeleteCategory removes a category.
func (app *App) StoreDeleteCategory(c *gin.Context) {
	store, err := storeOf(c, app, paramID(c, "id"))
	if err != nil {
		app.Static404(c)
		return
	}
	app.DB.Where("store_id = ?", store.ID).Delete(&models.StoreCategory{}, paramID(c, "cid"))
	setFlashSuccess(c, "Category removed.")
	c.Redirect(http.StatusFound, "/dashboard/store/"+strconv.Itoa(int(store.ID))+"/categories")
}

// StoreOrders lists orders captured at checkout.
func (app *App) StoreOrders(c *gin.Context) {
	store, err := storeOf(c, app, paramID(c, "id"))
	if err != nil {
		app.Static404(c)
		return
	}
	var orders []models.StoreOrder
	app.DB.Where("store_id = ?", store.ID).Order("id DESC").Find(&orders)
	app.Renderer.Render(c, http.StatusOK, "dashboard/store_orders", payloadMap{
		"Store": store, "Orders": orders, "StatusLabel": models.StoreOrderStatusLabel,
	})
}

// StoreOrderStatus updates fulfilment state.
func (app *App) StoreOrderStatus(c *gin.Context) {
	store, err := storeOf(c, app, paramID(c, "id"))
	if err != nil {
		app.Static404(c)
		return
	}
	var order models.StoreOrder
	if err := app.DB.Where("store_id = ?", store.ID).First(&order, paramID(c, "oid")).Error; err != nil {
		app.Static404(c)
		return
	}
	status, _ := strconv.Atoi(c.PostForm("status"))
	if status >= models.StoreOrderPending && status <= models.StoreOrderDelivered {
		app.DB.Model(&order).Update("status", status)
	}
	setFlashSuccess(c, "Order updated.")
	c.Redirect(http.StatusFound, "/dashboard/store/"+strconv.Itoa(int(store.ID))+"/orders")
}

// storeFromForm binds the shared store fields.
func storeFromForm(c *gin.Context) *models.WhatsAppStore {
	s := &models.WhatsAppStore{
		StoreName:   strings.TrimSpace(c.PostForm("store_name")),
		WhatsAppNo:  digitsOf(c.PostForm("whatsapp_no")),
		RegionCode:  strings.TrimSpace(c.PostForm("region_code")),
		Description: strings.TrimSpace(c.PostForm("description")),
		LogoURL:     strings.TrimSpace(c.PostForm("logo_url")),
		BannerURL:   strings.TrimSpace(c.PostForm("banner_url")),
	}
	if v, err := strconv.Atoi(c.PostForm("template_id")); err == nil {
		s.TemplateID = uint(v)
	}
	if s.TemplateID == 0 {
		s.TemplateID = 1
	}
	return s
}

// digitsOf strips everything but numbers from a phone string.
func digitsOf(s string) string {
	var b strings.Builder
	for _, r := range strings.TrimSpace(s) {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// ---------------------------------------------------------------------------
// Public store front (original: /whatsapp-store/{alias})
// ---------------------------------------------------------------------------

// storeItem is one cart line.
type storeItem struct {
	ID    uint    `json:"id"`
	Name  string  `json:"name"`
	Qty   int     `json:"qty"`
	Price float64 `json:"price"`
}

// PublicStore renders the storefront.
func (app *App) PublicStore(c *gin.Context) {
	slug := strings.ToLower(c.Param("slug"))
	var store models.WhatsAppStore
	if err := app.DB.Preload("Products").Preload("Categories").
		Where("url_alias = ? AND status = ?", slug, true).First(&store).Error; err != nil {
		app.Static404(c)
		return
	}
	var currency models.Currency
	app.DB.First(&currency, 1)
	app.Renderer.Render(c, http.StatusOK, "store/public", payloadMap{
		"Store": store, "Symbol": currencyOr(currency, "$"),
		"Title": store.StoreName,
	})
}

// PublicStoreOrder records the cart and returns the wa.me handoff URL.
func (app *App) PublicStoreOrder(c *gin.Context) {
	slug := strings.ToLower(c.Param("slug"))
	var store models.WhatsAppStore
	if err := app.DB.Where("url_alias = ? AND status = ?", slug, true).First(&store).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "store not found"})
		return
	}
	var items []storeItem
	if err := json.Unmarshal([]byte(c.PostForm("items")), &items); err != nil || len(items) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "empty cart"})
		return
	}
	var b strings.Builder
	total := 0.0
	raw, _ := json.Marshal(items)
	for _, it := range items {
		var p models.StoreProduct
		if err := app.DB.Where("whats_app_store_id = ?", store.ID).First(&p, it.ID).Error; err != nil {
			continue
		}
		qty := it.Qty
		if qty < 1 {
			qty = 1
		}
		total += p.SellingPrice * float64(qty)
		fmt.Fprintf(&b, "• %s ×%d — %.2f\n", p.Name, qty, p.SellingPrice*float64(qty))
	}
	if total == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "no valid items"})
		return
	}
	name := strings.TrimSpace(c.PostForm("name"))
	phone := strings.TrimSpace(c.PostForm("phone"))
	order := models.StoreOrder{
		StoreID:      store.ID,
		CustomerName: name, Phone: phone,
		Items: string(raw), Total: total, Status: models.StoreOrderPlaced,
	}
	app.DB.Create(&order)

	msg := fmt.Sprintf("Hello %s! I would like to order:\n%s\nTotal: %.2f\nName: %s\nPhone: %s",
		store.StoreName, b.String(), total, name, phone)
	wa := "https://wa.me/" + store.WhatsAppNo + "?text=" + url.QueryEscape(msg)
	c.JSON(http.StatusOK, gin.H{"whatsapp": wa, "total": total})
}

// StoreCheckoutQR is a convenience QR code of the store URL.
func (app *App) StoreCheckoutQR(c *gin.Context) {
	slug := strings.ToLower(c.Param("slug"))
	var store models.WhatsAppStore
	if err := app.DB.Where("url_alias = ?", slug).First(&store).Error; err != nil {
		app.Static404(c)
		return
	}
	png, err := services.QRCodePNG(app.Cfg.AppURL+"/store/"+slug, 360)
	if err != nil {
		app.Static404(c)
		return
	}
	c.Data(http.StatusOK, "image/png", png)
}

// currencyOr returns the icon or a fallback.
func currencyOr(c models.Currency, fallback string) string {
	if c.CurrencyIcon != "" {
		return c.CurrencyIcon
	}
	return fallback
}
