package models

import "time"

// Plan frequency constants (mirrors Plan::MONTHLY / Plan::YEARLY).
const (
	PlanMonthly = 1
	PlanYearly  = 2
)

// UnlimitedVCards marks a plan as having no card limit.
const UnlimitedVCards = -1

// Transaction types & statuses.
const (
	TxTypeManual     = 1
	TxTypeStripe     = 2
	TxTypeRazorpay   = 3
	TxStatusPending  = 0
	TxStatusApproved = 1
	TxStatusRejected = 2
)

// Currency ports currencies (currency_name, currency_icon, currency_code).
type Currency struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	CurrencyName string    `gorm:"size:170;uniqueIndex" json:"currency_name"`
	CurrencyIcon string    `gorm:"size:10" json:"currency_icon"`
	CurrencyCode string    `gorm:"size:10" json:"currency_code"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// Plan ports plans: name, no_of_vcards, currency_id, price, frequency,
// is_default and trial_days.
type Plan struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"size:191" json:"name"`
	NoOfVCards  int       `json:"no_of_vcards"`
	CurrencyID  uint      `json:"currency_id"`
	Price       float64   `json:"price"`
	Frequency   int       `gorm:"default:1" json:"frequency"` // 1=month, 2=year
	IsDefault   int       `gorm:"default:0" json:"is_default"`
	TrialDays   int       `gorm:"default:0" json:"trial_days"`
	Description string    `gorm:"size:255" json:"description"`
	IsActive    bool      `gorm:"default:true" json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Currency *Currency    `json:"currency,omitempty"`
	Feature  *PlanFeature `json:"feature,omitempty"`
}

// FrequencyLabel returns "Month" or "Year".
func (p *Plan) FrequencyLabel() string {
	if p.Frequency == PlanYearly {
		return "Year"
	}
	return "Month"
}

// PlanFeature ports plan_features with every boolean added by later
// migrations of the original (products, gallery, appointments, analytics,
// blog, seo ...).
type PlanFeature struct {
	ID               uint      `gorm:"primaryKey" json:"id"`
	PlanID           uint      `gorm:"uniqueIndex" json:"plan_id"`
	ProductsServices bool      `json:"products_services"`
	Testimonials     bool      `json:"testimonials"`
	HideBranding     bool      `json:"hide_branding"`
	EnquiryForm      bool      `json:"enquiry_form"`
	SocialLinks      bool      `json:"social_links"`
	PasswordProtect  bool      `json:"password"`
	CustomCSS        bool      `json:"custom_css"`
	CustomJS         bool      `json:"custom_js"`
	CustomFonts      bool      `json:"custom_fonts"`
	Gallery          bool      `json:"gallery"`
	Appointments     bool      `json:"appointments"`
	Analytics        bool      `json:"analytics"`
	Blog             bool      `json:"blog"`
	SEO              bool      `json:"seo"`
	Affiliation      bool      `json:"affiliation"`
	WhatsAppStore    bool      `json:"whatsapp_store"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// Subscription ports subscriptions: one active subscription per tenant.
type Subscription struct {
	ID            uint       `gorm:"primaryKey" json:"id"`
	TenantID      string     `gorm:"size:191;index" json:"tenant_id"`
	PlanID        uint       `json:"plan_id"`
	TransactionID string     `gorm:"size:191" json:"transaction_id"`
	PlanAmount    float64    `gorm:"default:0" json:"plan_amount"`
	PlanFrequency int        `gorm:"default:1" json:"plan_frequency"`
	StartsAt      time.Time  `json:"starts_at"`
	EndsAt        time.Time  `json:"ends_at"`
	TrialEndsAt   *time.Time `json:"trial_ends_at"`
	NoOfVCards    int        `json:"no_of_vcards"`
	Status        bool       `gorm:"default:false" json:"status"`
	PaymentType   int        `gorm:"default:0" json:"payment_type"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`

	Plan *Plan `json:"plan,omitempty"`
}

// Transaction ports transactions: subscription payments with gateway meta.
type Transaction struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	TenantID      string    `gorm:"size:191;index" json:"tenant_id"`
	TransactionID string    `gorm:"size:191;uniqueIndex" json:"transaction_id"`
	Amount        float64   `json:"amount"`
	Type          int       `json:"type"` // TxType*
	Status        int       `json:"status"`
	Meta          string    `gorm:"type:text" json:"meta"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}
