package models

import "time"

// Template mirrors the original `templates` table (TemplatesSeeder): the
// catalogue of card designs offered in the builder. IDs follow the seeder
// order: vcard1..38 (1-38), oldVcard12..37 (39-64), vcard39..42 (65-68).
type Template struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"size:100;uniqueIndex" json:"name"`
	Path      string    `gorm:"size:255" json:"path"` // preview image path
	IsActive  bool      `gorm:"default:true" json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ViewFile resolves the Go template file for a template row, mirroring the
// original VcardController::show() view resolution:
//
//	ids 1-38  -> vcardTemplates/vcardN       (current designs)
//	ids 39-64 -> oldVcardTemplates/vcardN    (legacy designs, oldVcardN names)
//	ids 65+   -> vcardTemplates/vcardN       (newest additions)
func (t Template) ViewFile() string {
	name := t.Name
	if t.ID >= 39 && t.ID <= 64 {
		// strip "oldVcard" prefix -> vcardN in the old tree
		if len(name) > 8 && name[:8] == "oldVcard" {
			name = "vcard" + name[8:]
		}
		return "oldvcard/" + name
	}
	return "vcard/" + name
}

// ProductViewFile resolves the product-listing companion page.
func (t Template) ProductViewFile() string {
	name := t.Name
	if t.ID >= 39 && t.ID <= 64 {
		if len(name) > 8 && name[:8] == "oldVcard" {
			name = "vcard" + name[8:]
		}
		return "oldproducts/" + name
	}
	return "products/" + name
}

// VcardSection mirrors vcard_sections: per-card show/hide switches for the
// public card sections ("managesection" in the original views).
type VcardSection struct {
	ID                    uint   `gorm:"primaryKey" json:"id"`
	VcardID               uint   `gorm:"uniqueIndex" json:"vcard_id"`
	Header                string `gorm:"size:20" json:"header"`
	ContactList           string `gorm:"size:20" json:"contact_list"`
	Services              string `gorm:"size:20" json:"services"`
	Products              string `gorm:"size:20" json:"products"`
	Galleries             string `gorm:"size:20" json:"galleries"`
	Blogs                 string `gorm:"size:20" json:"blogs"`
	Map                   string `gorm:"size:20" json:"map"`
	Testimonials          string `gorm:"size:20" json:"testimonials"`
	BusinessHours         string `gorm:"size:20" json:"business_hours"`
	Appointments          string `gorm:"size:20" json:"appointments"`
	Iframe                string `gorm:"size:20" json:"iframe"`
	Banner                string `gorm:"size:20" json:"banner"`
	InstaEmbed            string `gorm:"size:20" json:"insta_embed"`
	LinkedinEmbed         string `gorm:"size:20" json:"linkedin_embed"`
	PaymentLink           string `gorm:"size:20" json:"payment_link"`
	WhatsappStore         string `gorm:"size:20" json:"whatsapp_store"`
	OneSignalNotification string `gorm:"size:20" json:"one_signal_notification"`
	NewsLatterPopup       string `gorm:"size:20" json:"news_latter_popup"`
}

// Banner mirrors banners (card hero banner with CTA button).
type Banner struct {
	ID           uint   `gorm:"primaryKey" json:"id"`
	VcardID      uint   `gorm:"index" json:"vcard_id"`
	URL          string `gorm:"size:255" json:"url"`
	Title        string `gorm:"type:text" json:"title"`
	Description  string `gorm:"type:text" json:"description"`
	BannerButton string `gorm:"size:100" json:"banner_button"`
}

// Iframe mirrors iframes (embedded external content rows for a card).
type Iframe struct {
	ID      uint   `gorm:"primaryKey" json:"id"`
	VcardID uint   `gorm:"index" json:"vcard_id"`
	URL     string `gorm:"size:255" json:"url"`
}

// DynamicVcard mirrors dynamic_vcards (sticky floating contact bar styling).
type DynamicVcard struct {
	ID                   uint   `gorm:"primaryKey" json:"id"`
	VcardID              uint   `gorm:"uniqueIndex" json:"vcard_id"`
	PrimaryColor         string `gorm:"size:20" json:"primary_color"`
	BackColor            string `gorm:"size:20" json:"back_color"`
	BackSecondsColor     string `gorm:"size:20" json:"back_seconds_color"`
	ButtonTextColor      string `gorm:"size:20" json:"button_text_color"`
	TextLabelColor       string `gorm:"size:20" json:"text_label_color"`
	TextDescriptionColor string `gorm:"size:20" json:"text_description_color"`
	StickyBar            bool   `gorm:"default:false" json:"sticky_bar"`
	ButtonStyle          string `gorm:"size:50" json:"button_style"`
	CardsBack            string `gorm:"size:50" json:"cards_back"`
	SocialIconColor      string `gorm:"size:20" json:"social_icon_color"`
}

// VcardPaymentLink mirrors vcard_payment_links: UPI / link / QR-image pay
// buttons rendered on the card.
type VcardPaymentLink struct {
	ID          uint   `gorm:"primaryKey" json:"id"`
	VcardID     uint   `gorm:"index" json:"vcard_id"`
	Label       string `gorm:"size:191" json:"label"`
	Description string `gorm:"type:text" json:"description"`
	DisplayType int    `json:"display_type"`             // 2=UPI 3=LINK 4=IMAGE
	IconURL     string `gorm:"size:255" json:"icon_url"` // payment_link_image media
}

// AppointmentDetail mirrors appointment_details (paid appointments config).
type AppointmentDetail struct {
	ID      uint    `gorm:"primaryKey" json:"id"`
	VcardID uint    `gorm:"uniqueIndex" json:"vcard_id"`
	IsPaid  int     `json:"is_paid"`
	Price   float64 `json:"price"`
}

// UserSetting mirrors user_settings (key/value per user: payment gateway
// toggles, currency, card-level tweaks).
type UserSetting struct {
	ID     uint   `gorm:"primaryKey" json:"id"`
	UserID uint   `gorm:"index" json:"user_id"`
	Key    string `gorm:"size:100" json:"key"`
	Value  string `gorm:"type:text" json:"value"`
}

// QrcodeEdit mirrors qrcode_edits (custom QR colours / styles per card).
type QrcodeEdit struct {
	ID       uint   `gorm:"primaryKey" json:"id"`
	TenantID string `gorm:"size:191;index" json:"tenant_id"`
	VcardID  uint   `gorm:"index" json:"vcard_id"`
	Key      string `gorm:"size:100" json:"key"`
	Value    string `gorm:"size:255" json:"value"`
}
