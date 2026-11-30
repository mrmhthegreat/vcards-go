package http

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/mrmhthegreat/vcards-go/internal/models"
)

// ---------------------------------------------------------------------------
// Public landing (original: NFC cards page + order form)
// ---------------------------------------------------------------------------

// NfcLanding lists the physical NFC card products with an order form.
func (app *App) NfcLanding(c *gin.Context) {
	var cards []models.Nfc
	app.DB.Where("is_active = ?", true).Order("price").Find(&cards)
	var currency models.Currency
	app.DB.First(&currency, 1)
	symbol := "$"
	if currency.ID != 0 {
		symbol = currency.CurrencyIcon
	}
	app.Renderer.Render(c, http.StatusOK, "front/nfc", payloadMap{
		"Cards": cards, "Symbol": symbol,
	})
}

// NfcOrderSubmit stores an NFC order. Logged-in users attach their id;
// guests are allowed too (original NfcOrderController@store).
func (app *App) NfcOrderSubmit(c *gin.Context) {
	nfcID, _ := strconv.Atoi(c.PostForm("nfc_id"))
	qty, _ := strconv.Atoi(c.PostForm("quantity"))
	if qty < 1 {
		qty = 1
	}
	var nfc models.Nfc
	if err := app.DB.First(&nfc, nfcID).Error; err != nil {
		setFlashError(c, "Unknown NFC card selected.")
		c.Redirect(http.StatusFound, "/nfc")
		return
	}
	order := models.NfcOrder{
		NfcID:       nfc.ID,
		Name:        strings.TrimSpace(c.PostForm("name")),
		Designation: strings.TrimSpace(c.PostForm("designation")),
		Phone:       strings.TrimSpace(c.PostForm("phone")),
		Email:       strings.TrimSpace(c.PostForm("email")),
		Address:     strings.TrimSpace(c.PostForm("address")),
		CompanyName: strings.TrimSpace(c.PostForm("company_name")),
		RegionCode:  strings.TrimSpace(c.PostForm("region_code")),
		Quantity:    qty,
		Amount:      nfc.Price * float64(qty),
		OrderStatus: models.NfcPending,
	}
	if u := CtxUser(c); u != nil {
		order.UserID = u.ID
	}
	if order.Name == "" || order.Email == "" || order.Address == "" || order.Phone == "" {
		setFlashError(c, "Name, email, phone and address are required.")
		c.Redirect(http.StatusFound, "/nfc")
		return
	}
	if err := app.DB.Create(&order).Error; err != nil {
		setFlashError(c, "Could not place the order, please retry.")
		c.Redirect(http.StatusFound, "/nfc")
		return
	}
	setFlashSuccess(c, "Order placed! We will contact you at "+order.Email+" with payment and shipping details.")
	c.Redirect(http.StatusFound, "/nfc")
}

// ---------------------------------------------------------------------------
// Dashboard (original: /dashboard/nfc-orders)
// ---------------------------------------------------------------------------

// MyNfcOrders lists the user's NFC orders.
func (app *App) MyNfcOrders(c *gin.Context) {
	u := CtxUser(c)
	var orders []models.NfcOrder
	app.DB.Preload("Nfc").Where("user_id = ?", u.ID).Order("id DESC").Find(&orders)
	var currency models.Currency
	app.DB.First(&currency, 1)
	symbol := "$"
	if currency.ID != 0 {
		symbol = currency.CurrencyIcon
	}
	app.Renderer.Render(c, http.StatusOK, "dashboard/nfc_orders", payloadMap{
		"Orders": orders, "Symbol": symbol, "NfcStatusLabel": models.NfcStatusLabel,
	})
}

// NfcOrderCancel lets a user cancel a pending order.
func (app *App) NfcOrderCancel(c *gin.Context) {
	u := CtxUser(c)
	var order models.NfcOrder
	if err := app.DB.Where("user_id = ? AND id = ?", u.ID, paramID(c, "id")).First(&order).Error; err != nil {
		app.Static404(c)
		return
	}
	if order.OrderStatus == models.NfcPending {
		app.DB.Model(&order).Update("order_status", models.NfcCancel)
	}
	setFlashSuccess(c, "Order cancelled.")
	c.Redirect(http.StatusFound, "/dashboard/nfc")
}

// ---------------------------------------------------------------------------
// Admin (original super admin NFC management)
// ---------------------------------------------------------------------------

// AdminNfcOrders lists every order with status controls.
func (app *App) AdminNfcOrders(c *gin.Context) {
	var orders []models.NfcOrder
	app.DB.Preload("Nfc").Order("id DESC").Find(&orders)
	var currency models.Currency
	app.DB.First(&currency, 1)
	symbol := "$"
	if currency.ID != 0 {
		symbol = currency.CurrencyIcon
	}
	app.Renderer.Render(c, http.StatusOK, "admin/nfc_orders", payloadMap{
		"Orders": orders, "Symbol": symbol, "NfcStatusLabel": models.NfcStatusLabel,
	})
}

// AdminNfcCards manages the NFC product catalogue.
func (app *App) AdminNfcCards(c *gin.Context) {
	var cards []models.Nfc
	app.DB.Order("id").Find(&cards)
	app.Renderer.Render(c, http.StatusOK, "admin/nfc_cards", payloadMap{"Cards": cards})
}

// AdminNfcCardSave creates or updates an NFC product.
func (app *App) AdminNfcCardSave(c *gin.Context) {
	card := models.Nfc{
		Name:        strings.TrimSpace(c.PostForm("name")),
		Description: strings.TrimSpace(c.PostForm("description")),
	}
	card.Price, _ = strconv.ParseFloat(c.PostForm("price"), 64)
	if id := paramID(c, "id"); id != 0 {
		card.ID = id
		app.DB.Updates(&card)
	} else if card.Name != "" {
		card.IsActive = true
		app.DB.Create(&card)
	}
	setFlashSuccess(c, "NFC card saved.")
	c.Redirect(http.StatusFound, "/admin/nfc/cards")
}

// AdminNfcCardDelete removes an NFC product.
func (app *App) AdminNfcCardDelete(c *gin.Context) {
	app.DB.Delete(&models.Nfc{}, paramID(c, "id"))
	setFlashSuccess(c, "NFC card removed.")
	c.Redirect(http.StatusFound, "/admin/nfc/cards")
}

// AdminNfcOrderStatus updates the fulfilment status of an order.
func (app *App) AdminNfcOrderStatus(c *gin.Context) {
	var order models.NfcOrder
	if err := app.DB.First(&order, paramID(c, "id")).Error; err != nil {
		app.Static404(c)
		return
	}
	status, _ := strconv.Atoi(c.PostForm("status"))
	if status >= models.NfcPending && status <= models.NfcCancel {
		app.DB.Model(&order).Update("order_status", status)
	}
	setFlashSuccess(c, "Order status updated.")
	c.Redirect(http.StatusFound, "/admin/nfc")
}
