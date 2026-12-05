package http

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/mrmhthegreat/vcards-go/internal/models"
	"github.com/mrmhthegreat/vcards-go/internal/services"
)

// ---------------------------------------------------------------------------
// Public booking endpoints (original: /vcard/{alias}/appointments/*)
// ---------------------------------------------------------------------------

// AppointmentDates returns the next bookable dates as JSON for the card widget.
func (app *App) AppointmentDates(c *gin.Context) {
	card, ok := app.publicCard(c)
	if !ok {
		return
	}
	if !app.cardHasAppointments(card) {
		c.JSON(http.StatusOK, gin.H{"dates": nil, "message": "No availability announced."})
		return
	}
	dates := app.Apts.AvailableDates(card, 14)
	out := make([]gin.H, 0, len(dates))
	for _, d := range dates {
		out = append(out, gin.H{
			"value": d.Format("2006-01-02"),
			"day":   strconv.Itoa(d.Day()),
			"dow":   services.DayNames[int(d.Weekday())][:3],
		})
	}
	c.JSON(http.StatusOK, gin.H{"dates": out})
}

// AppointmentSlots returns free slots for one date as JSON.
func (app *App) AppointmentSlots(c *gin.Context) {
	card, ok := app.publicCard(c)
	if !ok {
		return
	}
	if !app.cardHasAppointments(card) {
		c.JSON(http.StatusOK, gin.H{"slots": nil, "message": "No availability announced."})
		return
	}
	date := c.Query("date")
	d, err := time.Parse("2006-01-02", date)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"slots": nil})
		return
	}
	slots := app.Apts.SlotsForDate(card, d)
	out := make([]gin.H, 0, len(slots))
	for _, s := range slots {
		out = append(out, gin.H{"from": s.From, "to": s.To})
	}
	c.JSON(http.StatusOK, gin.H{"slots": out})
}

// AppointmentBook stores a booking from the public card form.
func (app *App) AppointmentBook(c *gin.Context) {
	card, ok := app.publicCard(c)
	if !ok {
		return
	}
	if !app.cardHasAppointments(card) {
		app.Static404(c)
		return
	}
	apt, err := app.Apts.Book(card,
		strings.TrimSpace(c.PostForm("name")),
		strings.TrimSpace(c.PostForm("email")),
		strings.TrimSpace(c.PostForm("phone")),
		c.PostForm("date"), c.PostForm("from_time"), c.PostForm("to_time"),
		strings.TrimSpace(c.PostForm("notes")))
	if err != nil {
		setFlashError(c, "Booking failed: "+err.Error())
	} else {
		setFlashSuccess(c, "Request sent! You will hear back soon.")
		if owner := app.cardOwner(card); owner != nil {
			go app.Mailer.Send(owner.Email, "New appointment request",
				"Hi "+owner.FirstName+",\n\n"+apt.Name+" requested a slot on "+apt.Date+" from "+apt.FromTime+" to "+apt.ToTime+".\n\nReview it in your dashboard.")
		}
	}
	c.Redirect(http.StatusFound, "/"+card.URLAlias+"#appointments")
}

// publicCard loads the card from :alias and validates it is public.
func (app *App) publicCard(c *gin.Context) (*models.Vcard, bool) {
	card, err := app.Cards.FindByAlias(c.Param("alias"))
	if err != nil || !card.Status {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return nil, false
	}
	if card.Password != "" && sessionString(c, "card_unlock_"+strconv.Itoa(int(card.ID))) != "1" {
		c.JSON(http.StatusForbidden, gin.H{"error": "locked"})
		return nil, false
	}
	return card, true
}

// cardHasAppointments checks plan feature + configured windows.
func (app *App) cardHasAppointments(card *models.Vcard) bool {
	owner := app.cardOwner(card)
	if owner == nil || !app.Cards.FeatureAllowed(owner, "appointments") {
		return false
	}
	var cnt int64
	app.DB.Model(&models.Appointment{}).Where("vcard_id = ?", card.ID).Count(&cnt)
	return cnt > 0
}

// ---------------------------------------------------------------------------
// Dashboard (original: /dashboard/appointments/*)
// ---------------------------------------------------------------------------

// SectionAppointments shows bookings + the weekly availability editor.
func (app *App) SectionAppointments(c *gin.Context) {
	card, ok := app.sectionContext(c, "appointments")
	if !ok {
		return
	}
	var windows []models.Appointment
	app.DB.Where("vcard_id = ?", card.ID).Order("day_of_week, start_time").Find(&windows)
	// day-indexed view model (first window per day)
	type win struct{ StartTime, EndTime string }
	grid := make([]win, 7)
	for _, w := range windows {
		if w.DayOfWeek >= 0 && w.DayOfWeek < 7 && grid[w.DayOfWeek].StartTime == "" {
			grid[w.DayOfWeek] = win{w.StartTime, w.EndTime}
		}
	}
	var booked []models.ScheduleAppointment
	app.DB.Where("vcard_id = ?", card.ID).Order("date DESC, from_time").Find(&booked)
	app.Renderer.Render(c, http.StatusOK, "dashboard/section_appointments", sectionPayload(card).
		merge("Windows", grid).merge("Booked", booked).merge("DayNames", services.DayNames).
		merge("StatusLabel", models.AptStatusLabel))
}

// SaveAppointments stores the weekly availability grid.
func (app *App) SaveAppointments(c *gin.Context) {
	card, ok := app.sectionContext(c, "appointments")
	if !ok {
		return
	}
	var windows []models.Appointment
	for d := 0; d < 7; d++ {
		start := strings.TrimSpace(c.PostForm("start_" + strconv.Itoa(d)))
		end := strings.TrimSpace(c.PostForm("end_" + strconv.Itoa(d)))
		if start == "" || end == "" {
			continue
		}
		windows = append(windows, models.Appointment{DayOfWeek: d, StartTime: start, EndTime: end})
	}
	if err := app.Apts.SaveWindows(card, windows); err != nil {
		setFlashError(c, err.Error())
	} else {
		setFlashSuccess(c, "Availability saved.")
	}
	c.Redirect(http.StatusFound, "/dashboard/cards/"+strconv.Itoa(int(card.ID))+"/appointments")
}

// AppointmentStatus lets the owner approve / cancel / complete a booking.
func (app *App) AppointmentStatus(c *gin.Context) {
	var apt models.ScheduleAppointment
	if err := app.DB.First(&apt, paramID(c, "id")).Error; err != nil {
		app.Static404(c)
		return
	}
	card, err := ownerOfCard(c, app, apt.VcardID)
	if err != nil {
		app.Static404(c)
		return
	}
	status, _ := strconv.Atoi(c.PostForm("status"))
	if status < models.AptPending || status > models.AptDone {
		status = models.AptPending
	}
	app.DB.Model(&apt).Update("status", status)
	setFlashSuccess(c, "Appointment updated.")
	c.Redirect(http.StatusFound, "/dashboard/cards/"+strconv.Itoa(int(card.ID))+"/appointments")
}

// AppointmentICS downloads a calendar file for one booking.
func (app *App) AppointmentICS(c *gin.Context) {
	var apt models.ScheduleAppointment
	if err := app.DB.First(&apt, paramID(c, "id")).Error; err != nil {
		app.Static404(c)
		return
	}
	card, err := ownerOfCard(c, app, apt.VcardID)
	if err != nil {
		app.Static404(c)
		return
	}
	c.Header("Content-Disposition", `attachment; filename="appointment-`+apt.Date+`.ics"`)
	c.Data(http.StatusOK, "text/calendar; charset=utf-8", []byte(app.Apts.ICS(&apt, card)))
}
