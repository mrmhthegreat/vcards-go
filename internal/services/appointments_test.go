package services_test

import (
	"testing"
	"time"

	"github.com/mrmhthegreat/vcards-go/internal/models"
	"github.com/mrmhthegreat/vcards-go/internal/services"
)

// TestAppointmentSlotsAndBooking covers the booking flow: windows generate
// slots, booked slots are excluded and double-booking is rejected.
func TestAppointmentSlotsAndBooking(t *testing.T) {
	db := testDB(t)
	aptSvc := services.NewAppointmentService(db)

	var demo models.User
	if err := db.Where("email = ?", "demo@vcards.test").First(&demo).Error; err != nil {
		t.Fatalf("demo user: %v", err)
	}
	var card models.Vcard
	if err := db.Where("url_alias = ?", "demo").First(&card).Error; err != nil {
		t.Fatalf("demo card: %v", err)
	}

	// seed feature guarantees Mon-Fri 9:00-17:00 windows
	dates := aptSvc.AvailableDates(&card, 14)
	if len(dates) == 0 {
		t.Fatal("expected available dates for the demo card")
	}
	// find a future open day (skip today: its past slots are correctly dropped)
	today := time.Now().Format("2006-01-02")
	var picked time.Time
	var slots []services.Slot
	for _, d := range dates {
		if d.Format("2006-01-02") == today {
			continue
		}
		slots = aptSvc.SlotsForDate(&card, d)
		if len(slots) > 0 {
			picked = d
			break
		}
	}
	if len(slots) == 0 {
		t.Fatal("expected free slots on an open day")
	}
	// 9:00-17:00 must contain the 09:00-09:30 slot
	if slots[0].From != "09:00" {
		t.Fatalf("first slot = %s, want 09:00", slots[0].From)
	}

	// book it
	first := slots[0]
	apt, err := aptSvc.Book(&card, "Client", "client@example.com", "", picked.Format("2006-01-02"), first.From, first.To, "")
	if err != nil {
		t.Fatalf("book: %v", err)
	}
	if apt.Status != models.AptPending {
		t.Fatalf("status = %d, want pending", apt.Status)
	}

	// the same slot must not be offered again
	for _, s := range aptSvc.SlotsForDate(&card, picked) {
		if s.From == first.From {
			t.Fatalf("slot %s still offered after booking", s.From)
		}
	}

	// double booking fails
	if _, err := aptSvc.Book(&card, "Other", "other@example.com", "", picked.Format("2006-01-02"), first.From, first.To, ""); err == nil {
		t.Fatal("double booking should fail")
	}

	// ICS export contains the UID
	ics := aptSvc.ICS(apt, &card)
	if len(ics) == 0 || !contains(ics, "BEGIN:VCALENDAR") {
		t.Fatal("ICS export malformed")
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(sub) == 0 || indexOf(s, sub) >= 0)
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
