package services

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/mrmhthegreat/vcards-go/internal/models"
)

// AppointmentService ports the original appointment booking flow
// (AppointmentController + ScheduleAppointmentController): weekly
// availability windows per card, 30-minute slots and bookings.
type AppointmentService struct{ DB *gorm.DB }

// NewAppointmentService builds the service.
func NewAppointmentService(db *gorm.DB) *AppointmentService { return &AppointmentService{DB: db} }

// DayNames mirrors the original day_of_week convention (0 = Sunday).
var DayNames = []string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"}

// slotMinutes is the granularity of generated slots.
const slotMinutes = 30

// toMinutes converts "HH:MM" to minutes past midnight.
func toMinutes(hhmm string) int {
	parts := strings.Split(hhmm, ":")
	if len(parts) < 2 {
		return 0
	}
	h, _ := strconv.Atoi(parts[0])
	m, _ := strconv.Atoi(parts[1])
	return h*60 + m
}

// fromMinutes converts minutes past midnight to "HH:MM".
func fromMinutes(v int) string { return fmt.Sprintf("%02d:%02d", v/60, v%60) }

// AvailableDates returns the next `days` bookable dates for a card:
// dates whose weekday has at least one availability window.
func (s *AppointmentService) AvailableDates(card *models.Vcard, days int) []time.Time {
	var windows []models.Appointment
	s.DB.Where("vcard_id = ?", card.ID).Find(&windows)
	if len(windows) == 0 {
		return nil
	}
	open := map[int]bool{}
	for _, w := range windows {
		open[w.DayOfWeek] = true
	}
	var out []time.Time
	t := time.Now()
	for i := 0; i < days; i++ {
		d := t.AddDate(0, 0, i)
		if open[int(d.Weekday())] {
			out = append(out, d)
		}
	}
	return out
}

// Slot is one bookable time range.
type Slot struct{ From, To string }

// SlotsForDate generates free 30-minute slots for a date.
func (s *AppointmentService) SlotsForDate(card *models.Vcard, date time.Time) []Slot {
	var windows []models.Appointment
	s.DB.Where("vcard_id = ? AND day_of_week = ?", card.ID, int(date.Weekday())).
		Order("start_time").Find(&windows)

	// already booked ranges (pending or approved only)
	var booked []models.ScheduleAppointment
	s.DB.Where("vcard_id = ? AND date = ? AND status IN ?", card.ID, date.Format("2006-01-02"),
		[]int{models.AptPending, models.AptApproved}).Find(&booked)
	taken := map[int]bool{}
	for _, b := range booked {
		taken[toMinutes(b.FromTime)] = true
	}

	now := time.Now()
	var out []Slot
	for _, w := range windows {
		for m := toMinutes(w.StartTime); m+slotMinutes <= toMinutes(w.EndTime); m += slotMinutes {
			// skip past slots when booking for today
			if date.Format("2006-01-02") == now.Format("2006-01-02") {
				if m <= now.Hour()*60+now.Minute() {
					continue
				}
			}
			if taken[m] {
				continue
			}
			out = append(out, Slot{From: fromMinutes(m), To: fromMinutes(m + slotMinutes)})
		}
	}
	return out
}

// Book creates a booking after validating the slot is still free
// (original ScheduleAppointmentController@store).
func (s *AppointmentService) Book(card *models.Vcard, name, email, phone, date, from, to, notes string) (*models.ScheduleAppointment, error) {
	if name == "" || email == "" {
		return nil, fmt.Errorf("name and email are required")
	}
	d, err := time.Parse("2006-01-02", date)
	if err != nil {
		return nil, fmt.Errorf("invalid date")
	}
	valid := false
	for _, sl := range s.SlotsForDate(card, d) {
		if sl.From == from && sl.To == to {
			valid = true
			break
		}
	}
	if !valid {
		return nil, fmt.Errorf("that slot is no longer available")
	}
	apt := models.ScheduleAppointment{
		VcardID: card.ID, Name: name, Email: email, Phone: phone,
		Date: date, FromTime: from, ToTime: to, Notes: notes, Status: models.AptPending,
	}
	if err := s.DB.Create(&apt).Error; err != nil {
		return nil, err
	}
	return &apt, nil
}

// SaveWindows replaces the weekly availability of a card.
func (s *AppointmentService) SaveWindows(card *models.Vcard, windows []models.Appointment) error {
	return s.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("vcard_id = ?", card.ID).Delete(&models.Appointment{}).Error; err != nil {
			return err
		}
		for i := range windows {
			windows[i].VcardID = card.ID
			if windows[i].StartTime == "" || windows[i].EndTime == "" {
				continue
			}
			if toMinutes(windows[i].StartTime) >= toMinutes(windows[i].EndTime) {
				return fmt.Errorf("end time must be after start time")
			}
			if err := tx.Create(&windows[i]).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// ICS renders a calendar invitation for a booking (RFC 5545).
func (s *AppointmentService) ICS(apt *models.ScheduleAppointment, card *models.Vcard) string {
	day := apt.Date
	start, _ := time.ParseInLocation("2006-01-02 15:04", day+" "+apt.FromTime, time.Local)
	end, _ := time.ParseInLocation("2006-01-02 15:04", day+" "+apt.ToTime, time.Local)
	fmtUTC := func(t time.Time) string { return t.UTC().Format("20060102T150405Z") }
	summary := "Appointment with " + card.Name
	return strings.Join([]string{
		"BEGIN:VCALENDAR", "VERSION:2.0", "PRODID:-//vcards-go//appointments//EN",
		"BEGIN:VEVENT",
		"UID:apt-" + strconv.Itoa(int(apt.ID)) + "@vcards-go",
		"DTSTAMP:" + fmtUTC(time.Now()),
		"DTSTART:" + fmtUTC(start),
		"DTEND:" + fmtUTC(end),
		"SUMMARY:" + summary,
		"DESCRIPTION:Booked via " + card.Name + "'s digital vCard",
		"END:VEVENT", "END:VCALENDAR",
	}, "\r\n")
}
