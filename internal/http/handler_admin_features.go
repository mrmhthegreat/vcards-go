package http

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/mrmhthegreat/vcards-go/internal/models"
	"github.com/mrmhthegreat/vcards-go/internal/services"
)

// ---------------------------------------------------------------------------
// Admin: appointments (original sadmin appointments views)
// ---------------------------------------------------------------------------

// AdminAppointments lists all bookings across cards.
func (app *App) AdminAppointments(c *gin.Context) {
	var booked []models.ScheduleAppointment
	app.DB.Order("date DESC, from_time DESC").Find(&booked)
	// attach card names
	cards := map[uint]string{}
	var ids []uint
	for _, b := range booked {
		ids = append(ids, b.VcardID)
	}
	if len(ids) > 0 {
		var cs []models.Vcard
		app.DB.Select("id, name").Where("id IN ?", ids).Find(&cs)
		for _, cc := range cs {
			cards[cc.ID] = cc.Name
		}
	}
	app.Renderer.Render(c, http.StatusOK, "admin/appointments", payloadMap{
		"Booked": booked, "Cards": cards, "StatusLabel": models.AptStatusLabel,
	})
}

// AdminAppointmentDelete removes a booking.
func (app *App) AdminAppointmentDelete(c *gin.Context) {
	app.DB.Delete(&models.ScheduleAppointment{}, paramID(c, "id"))
	setFlashSuccess(c, "Appointment deleted.")
	c.Redirect(http.StatusFound, "/admin/appointments")
}

// ---------------------------------------------------------------------------
// Admin: WhatsApp stores
// ---------------------------------------------------------------------------

// AdminStores lists every store.
func (app *App) AdminStores(c *gin.Context) {
	var stores []models.WhatsAppStore
	app.DB.Order("id DESC").Find(&stores)
	type row struct {
		Store    models.WhatsAppStore
		Products int64
		Orders   int64
	}
	rows := make([]row, 0, len(stores))
	for _, s := range stores {
		var p, o int64
		app.DB.Model(&models.StoreProduct{}).Where("whats_app_store_id = ?", s.ID).Count(&p)
		app.DB.Model(&models.StoreOrder{}).Where("store_id = ?", s.ID).Count(&o)
		rows = append(rows, row{Store: s, Products: p, Orders: o})
	}
	app.Renderer.Render(c, http.StatusOK, "admin/stores", payloadMap{"Rows": rows})
}

// AdminStoreToggle flips a store's visibility.
func (app *App) AdminStoreToggle(c *gin.Context) {
	var store models.WhatsAppStore
	if err := app.DB.First(&store, paramID(c, "id")).Error; err != nil {
		app.Static404(c)
		return
	}
	app.DB.Model(&store).Update("status", !store.Status)
	setFlashSuccess(c, "Store visibility updated.")
	c.Redirect(http.StatusFound, "/admin/stores")
}

// ---------------------------------------------------------------------------
// Admin: affiliates (settings handled via AdminSettings keys)
// ---------------------------------------------------------------------------

// affiliatesSettingKeys are editable from the settings screen.
var affiliatesSettingKeys = []string{"enable_affiliation", "affiliation_amount", "affiliation_amount_type"}

// unused guard: keep services import referenced if handlers evolve.
var _ = services.DayNames
