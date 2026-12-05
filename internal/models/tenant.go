package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Tenant is the Go port of Laravel's MultiTenant model. Every registered
// user (except super admins) gets one tenant that owns cards, subscriptions
// and transactions. This mirrors the original vcards multi-tenancy where the
// tenants table is the billing/workspace boundary.
type Tenant struct {
	ID        string    `gorm:"size:191;primaryKey" json:"id"`
	Company   string    `gorm:"size:191" json:"company"`
	Username  string    `gorm:"size:191" json:"username"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// BeforeCreate assigns a UUID tenant id, matching Laravel's stancl-style ids.
func (t *Tenant) BeforeCreate(*gorm.DB) error {
	if t.ID == "" {
		t.ID = uuid.NewString()
	}
	return nil
}
