package models

import "time"

// ---------------------------------------------------------------------------
// Appointments (original: appointments + schedule_appointments tables)
// ---------------------------------------------------------------------------

// Appointment is one weekly availability window on a card
// (original appointments: day_of_week 0=Sunday..6=Saturday).
type Appointment struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	VcardID   uint      `gorm:"index" json:"vcard_id"`
	DayOfWeek int       `json:"day_of_week"`
	StartTime string    `gorm:"size:20" json:"start_time"`
	EndTime   string    `gorm:"size:20" json:"end_time"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ScheduleAppointment statuses (original: pending/approved/cancelled flags).
const (
	AptPending  = 0
	AptApproved = 1
	AptCancel   = 2
	AptDone     = 3
)

// ScheduleAppointment is a booking made by a visitor
// (original schedule_appointments).
type ScheduleAppointment struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	VcardID   uint      `gorm:"index" json:"vcard_id"`
	Name      string    `gorm:"size:191" json:"name"`
	Email     string    `gorm:"size:191" json:"email"`
	Phone     string    `gorm:"size:30" json:"phone"`
	Date      string    `gorm:"size:20" json:"date"` // YYYY-MM-DD
	FromTime  string    `gorm:"size:20" json:"from_time"`
	ToTime    string    `gorm:"size:20" json:"to_time"`
	Status    int       `gorm:"default:0" json:"status"` // Apt*
	Notes     string    `gorm:"size:255" json:"notes"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ---------------------------------------------------------------------------
// NFC orders (original: nfcs + nfc_orders tables)
// ---------------------------------------------------------------------------

// Nfc is a physical NFC card product sold by the platform (original nfcs).
type Nfc struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"size:191" json:"name"`
	Description string    `gorm:"type:text" json:"description"`
	Price       float64   `json:"price"`
	ImageURL    string    `gorm:"size:255" json:"image_url"`
	IsActive    bool      `gorm:"default:true" json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// NfcOrder statuses.
const (
	NfcPending = 0
	NfcPaid    = 1
	NfcShipped = 2
	NfcDeliver = 3
	NfcCancel  = 4
)

// NfcOrder is a visitor/user order of physical NFC cards
// (original nfc_orders: name, designation, phone, email, address,
// company_name, card_type, order_status, quantity, region_code).
type NfcOrder struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	UserID      uint      `gorm:"index" json:"user_id"`
	VcardID     *uint     `json:"vcard_id"`
	NfcID       uint      `json:"nfc_id"`
	Name        string    `gorm:"size:191" json:"name"`
	Designation string    `gorm:"size:191" json:"designation"`
	Phone       string    `gorm:"size:30" json:"phone"`
	Email       string    `gorm:"size:191" json:"email"`
	Address     string    `gorm:"type:text" json:"address"`
	CompanyName string    `gorm:"size:191" json:"company_name"`
	RegionCode  string    `gorm:"size:10" json:"region_code"`
	Quantity    int       `gorm:"default:1" json:"quantity"`
	OrderStatus int       `gorm:"default:0" json:"order_status"` // Nfc*
	Amount      float64   `json:"amount"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Nfc *Nfc `gorm:"foreignKey:NfcID" json:"nfc,omitempty"`
}

// ---------------------------------------------------------------------------
// Affiliates (original: affiliate_users + withdrawals tables, affiliate_code
// column on users, affiliation_amount / affiliation_amount_type settings)
// ---------------------------------------------------------------------------

// Affiliation amount types (original setting affiliation_amount_type).
const (
	AffiliatePercent = "percentage"
	AffiliateFixed   = "fixed"
)

// AffiliateUser is the commission ledger: one row per referred user that
// generated commission (original affiliate_users).
type AffiliateUser struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	AffiliatedBy uint      `gorm:"index" json:"affiliated_by"` // referrer user id
	UserID       uint      `gorm:"index" json:"user_id"`       // referred user id
	Amount       float64   `json:"amount"`
	IsVerified   bool      `gorm:"default:false" json:"is_verified"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`

	Referred *User `gorm:"foreignKey:UserID;references:ID" json:"referred,omitempty"`
}

// Withdrawal is an affiliate payout request (original withdrawals).
type Withdrawal struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	UserID        uint      `gorm:"index" json:"user_id"`
	Email         string    `gorm:"size:191" json:"email"`
	Amount        float64   `json:"amount"`
	IsApproved    int       `gorm:"default:0" json:"is_approved"` // 0 pending 1 approved 2 rejected
	RejectionNote string    `gorm:"type:text" json:"rejection_note"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// Withdrawal approval states.
const (
	WithdrawPending  = 0
	WithdrawApproved = 1
	WithdrawRejected = 2
)

// ---------------------------------------------------------------------------
// WhatsApp stores (original: whatsapp_stores + whatsapp_store_products +
// store product categories + wp_store_templates)
// ---------------------------------------------------------------------------

// WhatsAppStore templates (original wp_store_templates seeded 4+ entries).
var StoreTemplateNames = map[uint]string{
	1: "Classic",
	2: "Grocery",
	3: "Restaurant",
	4: "Cloth Store",
	5: "Home Decor",
}

// WhatsAppStore is a chat-first product catalog (original whatsapp_stores).
type WhatsAppStore struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	URLAlias    string    `gorm:"size:191;uniqueIndex" json:"url_alias"`
	StoreName   string    `gorm:"size:191" json:"store_name"`
	RegionCode  string    `gorm:"size:10" json:"region_code"`
	WhatsAppNo  string    `gorm:"size:30" json:"whatsapp_no"`
	TemplateID  uint      `gorm:"default:1" json:"template_id"`
	TenantID    string    `gorm:"size:191;index" json:"tenant_id"`
	Description string    `gorm:"size:255" json:"description"`
	LogoURL     string    `gorm:"size:255" json:"logo_url"`
	BannerURL   string    `gorm:"size:255" json:"banner_url"`
	Status      bool      `gorm:"default:true" json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Products   []StoreProduct  `gorm:"foreignKey:WhatsAppStoreID" json:"products,omitempty"`
	Categories []StoreCategory `gorm:"foreignKey:StoreID" json:"categories,omitempty"`
	Template   *StoreTemplate  `gorm:"foreignKey:TemplateID" json:"template,omitempty"`
	Orders     []StoreOrder    `gorm:"foreignKey:StoreID" json:"orders,omitempty"`
}

// StoreTemplate ports wp_store_templates.
type StoreTemplate struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"size:191" json:"name"`
	IsActive  bool      `gorm:"default:true" json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// StoreCategory groups products inside a store.
type StoreCategory struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	StoreID   uint      `gorm:"index" json:"store_id"`
	Name      string    `gorm:"size:191" json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// StoreProduct is a catalog item (original whatsapp_store_products).
type StoreProduct struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	WhatsAppStoreID uint      `gorm:"index" json:"whatsapp_store_id"`
	Name            string    `gorm:"size:191" json:"name"`
	Description     string    `gorm:"type:text" json:"description"`
	CategoryID      uint      `gorm:"index" json:"category_id"`
	NetPrice        float64   `json:"net_price"`
	SellingPrice    float64   `json:"selling_price"`
	CurrencyID      uint      `json:"currency_id"`
	ImageURL        string    `gorm:"size:255" json:"image_url"`
	IsAvailable     bool      `gorm:"default:true" json:"is_available"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// StoreOrder statuses.
const (
	StoreOrderPending   = 0
	StoreOrderPlaced    = 1
	StoreOrderShipped   = 2
	StoreOrderDelivered = 3
)

// StoreOrder is a checkout captured before the WhatsApp handoff.
type StoreOrder struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	StoreID      uint      `gorm:"index" json:"store_id"`
	CustomerName string    `gorm:"size:191" json:"customer_name"`
	Phone        string    `gorm:"size:30" json:"phone"`
	Items        string    `gorm:"type:text" json:"items"` // JSON [{id,name,qty,price}]
	Total        float64   `json:"total"`
	Status       int       `gorm:"default:1" json:"status"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// NfcStatusLabel maps order status to a display label.
func NfcStatusLabel(s int) string {
	switch s {
	case NfcPending:
		return "Pending payment"
	case NfcPaid:
		return "Paid"
	case NfcShipped:
		return "Shipped"
	case NfcDeliver:
		return "Delivered"
	case NfcCancel:
		return "Cancelled"
	}
	return "Unknown"
}

// AptStatusLabel maps appointment status to a display label.
func AptStatusLabel(s int) string {
	switch s {
	case AptPending:
		return "Pending"
	case AptApproved:
		return "Approved"
	case AptCancel:
		return "Cancelled"
	case AptDone:
		return "Completed"
	}
	return "Unknown"
}

// StoreOrderStatusLabel maps store order status to a display label.
func StoreOrderStatusLabel(s int) string {
	switch s {
	case StoreOrderPending:
		return "Pending"
	case StoreOrderPlaced:
		return "Placed"
	case StoreOrderShipped:
		return "Shipped"
	case StoreOrderDelivered:
		return "Delivered"
	}
	return "Unknown"
}
