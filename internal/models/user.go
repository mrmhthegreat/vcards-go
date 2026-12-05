package models

import (
	"time"
)

// Role constants — the Go equivalent of the original spatie/laravel-permission
// roles seeded by DefaultRoleSeeder ("super_admin" and "user").
const (
	RoleSuperAdmin = "super_admin"
	RoleUser       = "user"
)

// User mirrors the original users table (first_name, last_name, email,
// contact, region_code, language, tenant_id ...) plus a role column that
// replaces the spatie role pivot for this port.
type User struct {
	ID              uint       `gorm:"primaryKey" json:"id"`
	FirstName       string     `gorm:"size:191;not null" json:"first_name"`
	LastName        string     `gorm:"size:191;not null" json:"last_name"`
	Email           string     `gorm:"size:191;uniqueIndex;not null" json:"email"`
	Contact         string     `gorm:"size:191" json:"contact"`
	RegionCode      string     `gorm:"size:10" json:"region_code"`
	Language        string     `gorm:"size:10;default:en" json:"language"`
	Role            string     `gorm:"size:50;default:user" json:"role"`
	IsActive        bool       `gorm:"default:true" json:"is_active"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Password        string     `gorm:"size:191;not null" json:"-"`
	AffiliateCode   string     `gorm:"size:30;index" json:"affiliate_code"`
	ReferredBy      uint       `gorm:"default:0;index" json:"referred_by"` // referrer user id
	TenantID        string     `gorm:"size:191" json:"tenant_id"`
	RememberToken   string     `gorm:"size:100" json:"-"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`

	Tenant *Tenant `gorm:"foreignKey:ID;references:TenantID" json:"tenant,omitempty"`
}

// FullName returns "First Last".
func (u *User) FullName() string {
	return u.FirstName + " " + u.LastName
}

// IsSuperAdmin reports whether the user may access the admin area.
func (u *User) IsSuperAdmin() bool { return u.Role == RoleSuperAdmin }

// PersonalAccessToken is the Sanctum equivalent: API bearer tokens whose
// raw value is only shown once, only the hash is stored.
type PersonalAccessToken struct {
	ID            uint       `gorm:"primaryKey" json:"id"`
	TokenableType string     `gorm:"size:191;index:idx_tokenable" json:"tokenable_type"`
	TokenableID   uint       `gorm:"index:idx_tokenable" json:"tokenable_id"`
	Name          string     `gorm:"size:191" json:"name"`
	Token         string     `gorm:"size:64;uniqueIndex" json:"-"`
	Abilities     string     `gorm:"type:text" json:"abilities"`
	LastUsedAt    *time.Time `json:"last_used_at"`
	ExpiresAt     *time.Time `json:"expires_at"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

// PasswordReset mirrors Laravel's password_resets table.
type PasswordReset struct {
	Email     string    `gorm:"size:191;primaryKey" json:"email"`
	Token     string    `gorm:"size:191;index" json:"token"`
	CreatedAt time.Time `json:"created_at"`
}
