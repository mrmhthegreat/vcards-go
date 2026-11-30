package models

import "time"

// Setting is the key/value store for site configuration, equivalent to the
// original `settings` table managed from the admin panel.
type Setting struct {
	Key       string    `gorm:"size:191;primaryKey" json:"key"`
	Value     string    `gorm:"type:text" json:"value"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Template ports templates: the public card layouts a user can pick.
// FrontSlider ports front_sliders (home hero slides).
type FrontSlider struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Title     string    `gorm:"size:191" json:"title"`
	SubTitle  string    `gorm:"size:255" json:"sub_title"`
	ImageURL  string    `gorm:"size:255" json:"image_url"`
	BtnText   string    `gorm:"size:100" json:"btn_text"`
	BtnLink   string    `gorm:"size:255" json:"btn_link"`
	IsActive  bool      `gorm:"default:true" json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// FrontTestimonial ports front_testimonials (landing page quotes).
type FrontTestimonial struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"size:191" json:"name"`
	Position    string    `gorm:"size:191" json:"position"`
	Description string    `gorm:"type:text" json:"description"`
	ImageURL    string    `gorm:"size:255" json:"image_url"`
	IsActive    bool      `gorm:"default:true" json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// FrontFAQ ports front_f_a_qs (landing page FAQ entries).
type FrontFAQ struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Question  string    `gorm:"size:255" json:"question"`
	Answer    string    `gorm:"type:text" json:"answer"`
	IsActive  bool      `gorm:"default:true" json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// FrontFeature ports features (landing page feature grid).
type FrontFeature struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Title       string    `gorm:"size:191" json:"title"`
	Description string    `gorm:"type:text" json:"description"`
	Icon        string    `gorm:"size:50" json:"icon"` // svg icon key
	IsActive    bool      `gorm:"default:true" json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Blog is the marketing blog of the landing site (original `blogs`).
type Blog struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Title       string    `gorm:"size:191" json:"title"`
	Slug        string    `gorm:"size:191;uniqueIndex" json:"slug"`
	Description string    `gorm:"type:text" json:"description"`
	ImageURL    string    `gorm:"size:255" json:"image_url"`
	IsActive    bool      `gorm:"default:true" json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// ContactMessage stores contact-us submissions (original `contact_us`).
type ContactMessage struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"size:191" json:"name"`
	Email     string    `gorm:"size:191" json:"email"`
	Phone     string    `gorm:"size:191" json:"phone"`
	Subject   string    `gorm:"size:191" json:"subject"`
	Message   string    `gorm:"type:text" json:"message"`
	IsRead    bool      `gorm:"default:false" json:"is_read"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// CustomPage replaces the original privacy_policies / term_conditions /
// custom_pages single-row models with one flexible pages model.
type CustomPage struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Title     string    `gorm:"size:191" json:"title"`
	Slug      string    `gorm:"size:191;uniqueIndex" json:"slug"`
	Content   string    `gorm:"type:text" json:"content"`
	IsActive  bool      `gorm:"default:true" json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// EmailSubscription ports email_subscriptions (newsletter).
type EmailSubscription struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Email     string    `gorm:"size:191;uniqueIndex" json:"email"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// PaymentGatewayModel ports payment_gateways: admin-managed gateway config.
type PaymentGatewayModel struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Slug        string    `gorm:"size:50;uniqueIndex" json:"slug"` // stripe|razorpay|manual
	Name        string    `gorm:"size:100" json:"name"`
	IsActive    bool      `gorm:"default:false" json:"is_active"`
	TestMode    bool      `gorm:"default:true" json:"test_mode"`
	Credentials string    `gorm:"type:text" json:"-"` // JSON blob: keys
	CallbackURL string    `gorm:"size:255" json:"callback_url"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
