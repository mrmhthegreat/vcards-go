package models

import (
	"strconv"
	"strings"
	"time"
)

// Vcard is the central model of the platform, a 1:1 port of the original
// `vcards` table: identity, template selection, cover media, SEO, language,
// section toggles and the relation rows the public card renders.
type Vcard struct {
	ID            uint   `gorm:"primaryKey" json:"id"`
	TenantID      string `gorm:"size:191;index" json:"tenant_id"`
	UserID        uint   `gorm:"index" json:"user_id"`
	URLAlias      string `gorm:"size:191;uniqueIndex" json:"url_alias"`
	Name          string `gorm:"size:191;not null" json:"name"`
	Occupation    string `gorm:"size:191" json:"occupation"`
	FirstName     string `gorm:"size:191" json:"first_name"`
	LastName      string `gorm:"size:191" json:"last_name"`
	Email         string `gorm:"size:191" json:"email"`
	RegionCode    string `gorm:"size:10" json:"region_code"`
	Phone         string `gorm:"size:191" json:"phone"`
	AltPhone      string `gorm:"size:191" json:"alternative_phone"`
	AltEmail      string `gorm:"size:191" json:"alternative_email"`
	AltRegionCode string `gorm:"size:10" json:"alternative_region_code"`
	Location      string `gorm:"size:191" json:"location"`
	Company       string `gorm:"size:191" json:"company"`
	JobTitle      string `gorm:"size:191" json:"job_title"`
	DOB           string `gorm:"size:20" json:"dob"`
	DobIcon       string `gorm:"size:50" json:"dob_icon"`
	Description   string `gorm:"type:text" json:"description"`

	TemplateID uint   `json:"template_id"`
	ShareBtn   bool   `gorm:"default:true" json:"share_btn"`
	Status     bool   `gorm:"default:true" json:"status"`
	Password   string `gorm:"size:191" json:"-"`
	Branding   bool   `gorm:"default:false" json:"branding"` // show "made with vCards"

	FontFamily string `gorm:"size:100;default:Poppins" json:"font_family"`
	FontSize   string `gorm:"size:10" json:"font_size"`
	CustomCSS  string `gorm:"type:text" json:"custom_css"`
	CustomJS   string `gorm:"type:text" json:"custom_js"`

	// cover media: 0 image / 1 video / 2 youtube link (Vcard::VIDEO etc.)
	CoverType      int    `gorm:"default:0" json:"cover_type"`
	CoverImageType int    `gorm:"default:0" json:"cover_image_type"`
	CoverURL       string `gorm:"size:255" json:"cover_url"`
	ProfileURL     string `gorm:"size:255" json:"profile_url"`
	YoutubeLink    string `gorm:"size:255" json:"youtube_link"`

	// location: 0 map embed / 1 address text
	LocationType     int    `gorm:"default:0" json:"location_type"`
	LocationURL      string `gorm:"size:255" json:"location_url"`
	LocationEmbedTag string `gorm:"type:text" json:"location_embed_tag"`

	// SEO (plan-gated in the original)
	MetaDescription string `gorm:"size:255" json:"meta_description"`
	MetaKeyword     string `gorm:"size:255" json:"meta_keyword"`
	SiteTitle       string `gorm:"size:191" json:"site_title"`
	HomeTitle       string `gorm:"size:191" json:"home_title"`

	// language switcher on the card (Vcard::LANGUAGE_ENABLE == 1)
	Language       string `gorm:"size:10;default:en" json:"default_language"`
	LanguageEnable int    `gorm:"default:0" json:"language_enable"`
	WeekFormat     int    `gorm:"default:1" json:"week_format"` // 1 Mon-first, 2 Sun-first

	IsVerified      int    `gorm:"default:0" json:"is_verified"`
	MadeBy          string `gorm:"size:191" json:"made_by"`
	MadeByUrl       string `gorm:"size:255" json:"made_by_url"`
	GoogleAnalytics string `gorm:"type:text" json:"google_analytics"`

	// feature toggles stored as 0/1 like the original columns
	EnableAffiliation     int `gorm:"default:0" json:"enable_affiliation"`
	EnableContact         int `gorm:"default:1" json:"enable_contact"`
	EnableDownloadQrCode  int `gorm:"default:1" json:"enable_download_qr_code"`
	EnableEnquiryForm     int `gorm:"default:1" json:"enable_enquiry_form"`
	ShowProductEnquiryBtn int `gorm:"default:1" json:"show_product_enquiry_btn"`
	ShowServiceEnquiryBtn int `gorm:"default:1" json:"show_service_enquiry_btn"`
	ShowQrCode            int `gorm:"default:1" json:"show_qr_code"`
	QrCodeDownloadSize    int `gorm:"default:130" json:"qr_code_download_size"`
	ServicesSliderView    int `gorm:"default:0" json:"services_slider_view"`
	HideStickybar         int `gorm:"default:0" json:"hide_stickybar"`
	WhatsappShare         int `gorm:"default:1" json:"whatsapp_share"`

	// legal pages shown by the card
	PrivacyPolicy string `gorm:"type:text" json:"privacy_policy"`
	TermCondition string `gorm:"type:text" json:"term_condition"`

	// embed tags (instagram/linkedin html) + QR media + brand colors
	InstagramEmbed string `gorm:"type:text" json:"instagram_embed"`
	LinkedinEmbed  string `gorm:"type:text" json:"linkedin_embed"`
	QRMediaURL     string `gorm:"size:255" json:"qr_media_url"`

	PrimaryColor    string `gorm:"size:20;default:#6366f1" json:"primary_color"`
	BackgroundColor string `gorm:"size:20;default:#ffffff" json:"background_color"`
	TextColor       string `gorm:"size:20;default:#111827" json:"text_color"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// relations (loaded for the public card)
	Services          []VcardService    `json:"services,omitempty"`
	Blogs             []VcardBlog       `json:"blogs,omitempty"`
	Testimonials      []Testimonial     `json:"testimonials,omitempty"`
	SocialLink        *SocialLink       `json:"social_link,omitempty"`
	BusinessHours     []BusinessHour    `json:"business_hours,omitempty"`
	CustomLinks       []CustomLink      `json:"custom_links,omitempty"`
	GalleryImages     []GalleryImage    `json:"gallery_images,omitempty"`
	GalleryCategories []GalleryCategory `json:"gallery_categories,omitempty"`
	Products          []Product         `json:"products,omitempty"`
	Enquiries         []Enquiry         `json:"enquiries,omitempty"`
}

// VcardService ports vcard_services (name, description, service_url, amount).
type VcardService struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	VcardID     uint      `gorm:"index" json:"vcard_id"`
	Name        string    `gorm:"size:191;not null" json:"name"`
	Description string    `gorm:"type:text" json:"description"`
	ServiceURL  string    `gorm:"size:255" json:"service_url"`
	Icon        string    `gorm:"size:255" json:"service_icon"`
	Amount      float64   `json:"amount"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// VcardBlog ports vcard_blogs (title, description, icon, slug).
type VcardBlog struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	VcardID     uint      `gorm:"index" json:"vcard_id"`
	Title       string    `gorm:"size:191;not null" json:"title"`
	Slug        string    `gorm:"size:191" json:"slug"`
	Description string    `gorm:"type:text" json:"description"`
	Icon        string    `gorm:"size:255" json:"blog_icon"`
	Status      int       `gorm:"default:1" json:"status"`
	ImageURL    string    `gorm:"size:255" json:"image_url"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Testimonial ports testimonials (name, description per card).
type Testimonial struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	VcardID     uint      `gorm:"index" json:"vcard_id"`
	Name        string    `gorm:"size:191;not null" json:"name"`
	Description string    `gorm:"type:text" json:"description"`
	ImageURL    string    `gorm:"size:255" json:"image_url"`
	Rating      int       `gorm:"default:5" json:"rating"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// SocialLink ports social_links: one row per card with a column per platform
// plus the free-form social_links JSON column of the original.
type SocialLink struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	VcardID    uint      `gorm:"uniqueIndex" json:"vcard_id"`
	Website    string    `gorm:"size:255" json:"website"`
	Facebook   string    `gorm:"size:255" json:"facebook"`
	Twitter    string    `gorm:"size:255" json:"twitter"`
	Instagram  string    `gorm:"size:255" json:"instagram"`
	LinkedIn   string    `gorm:"size:255" json:"linkedin"`
	Youtube    string    `gorm:"size:255" json:"youtube"`
	WhatsApp   string    `gorm:"size:255" json:"whatsapp"`
	Pinterest  string    `gorm:"size:255" json:"pinterest"`
	Reddit     string    `gorm:"size:255" json:"reddit"`
	Tumblr     string    `gorm:"size:255" json:"tumblr"`
	ExtraLinks string    `gorm:"type:text" json:"social_links"` // json column
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// Platforms returns the non-empty social platforms in display order.
func (s *SocialLink) Platforms() []struct{ Key, Value string } {
	all := []struct{ Key, Value string }{
		{"website", s.Website}, {"facebook", s.Facebook}, {"twitter", s.Twitter},
		{"instagram", s.Instagram}, {"linkedin", s.LinkedIn}, {"youtube", s.Youtube},
		{"whatsapp", s.WhatsApp}, {"pinterest", s.Pinterest}, {"reddit", s.Reddit},
		{"tumblr", s.Tumblr},
	}
	out := make([]struct{ Key, Value string }, 0, len(all))
	for _, p := range all {
		if p.Value != "" {
			out = append(out, p)
		}
	}
	return out
}

// BusinessHour ports business_hours (day_of_week: 1=Monday .. 7=Sunday,
// exactly the original BusinessHour::MON..SUN constants).
type BusinessHour struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	VcardID   uint      `gorm:"index" json:"vcard_id"`
	DayOfWeek int       `json:"day_of_week"`
	StartTime string    `gorm:"size:10" json:"start_time"`
	EndTime   string    `gorm:"size:10" json:"end_time"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// DayName returns the weekday label for day_of_week.
func (b *BusinessHour) DayName() string {
	names := map[int]string{1: "Monday", 2: "Tuesday", 3: "Wednesday",
		4: "Thursday", 5: "Friday", 6: "Saturday", 7: "Sunday"}
	return names[b.DayOfWeek]
}

// CustomLink ports custom_links on a card.
type CustomLink struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	VcardID      uint      `gorm:"index" json:"vcard_id"`
	Title        string    `gorm:"size:191" json:"link_name"`
	URL          string    `gorm:"size:255" json:"link"`
	Icon         string    `gorm:"size:50" json:"icon"`
	Color        string    `gorm:"size:20" json:"button_color"`
	ButtonType   string    `gorm:"size:20;default:rounded" json:"button_type"`
	ShowAsButton bool      `gorm:"default:false" json:"show_as_button"`
	OpenNewTab   bool      `gorm:"default:true" json:"open_new_tab"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// GalleryImage ports galleries (type image/file/video/audio + category).
type GalleryImage struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	VcardID    uint      `gorm:"index" json:"vcard_id"`
	CategoryID uint      `gorm:"index" json:"category_id"`
	Type       string    `gorm:"size:20;default:image" json:"type"`
	TypeV      int       `gorm:"-" json:"-"`
	Link       string    `gorm:"size:255" json:"link"`
	ImageURL   string    `gorm:"size:255" json:"gallery_image"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// TypeInt maps the type string to the original Gallery::TYPE_* constants
// (0 image, 2 file, 3 video, 4 audio).
func (g GalleryImage) TypeInt() int {
	switch strings.ToLower(g.Type) {
	case "file":
		return 2
	case "video":
		return 3
	case "audio":
		return 4
	default:
		return 0
	}
}

// GalleryCategory ports gallery_categories.
type GalleryCategory struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	VcardID   uint      `gorm:"index" json:"vcard_id"`
	Name      string    `gorm:"size:191" json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Product ports products (name, currency_id, price, description, product_url).
type Product struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	VcardID     uint      `gorm:"index" json:"vcard_id"`
	CategoryID  uint      `gorm:"index" json:"category_id"`
	CurrencyID  uint      `json:"currency_id"`
	Name        string    `gorm:"size:191;not null" json:"name"`
	Price       string    `gorm:"size:50;default:0" json:"price"`
	Description string    `gorm:"type:text" json:"description"`
	ProductURL  string    `gorm:"size:255" json:"product_url"`
	Icon        string    `gorm:"size:255" json:"product_icon"`
	ImageURL    string    `gorm:"size:255" json:"cover_url"`
	StoreName   string    `gorm:"size:191" json:"store_name"`
	IsAvailable bool      `gorm:"default:true" json:"is_available"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// PriceFloat parses the price column.
func (p Product) PriceFloat() float64 {
	f, _ := strconv.ParseFloat(strings.TrimSpace(p.Price), 64)
	return f
}

// ProductCategory ports product_categories.
type ProductCategory struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	VcardID   uint      `gorm:"index" json:"vcard_id"`
	Name      string    `gorm:"size:191" json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Enquiry ports enquiries submitted through the public card contact form.
type Enquiry struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	VcardID   uint      `gorm:"index" json:"vcard_id"`
	Name      string    `gorm:"size:191" json:"name"`
	Email     string    `gorm:"size:191" json:"email"`
	Phone     string    `gorm:"size:191" json:"phone"`
	Message   string    `gorm:"type:text" json:"message"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Analytic ports analytics: one row per public card view.
type Analytic struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	VcardID   uint      `gorm:"index" json:"vcard_id"`
	Session   string    `gorm:"size:191" json:"session"`
	URI       string    `gorm:"size:255" json:"uri"`
	Source    string    `gorm:"size:100" json:"source"`
	Country   string    `gorm:"size:100" json:"country"`
	Browser   string    `gorm:"size:100" json:"browser"`
	Device    string    `gorm:"size:100" json:"device"`
	OS        string    `gorm:"column:operating_system;size:100" json:"operating_system"`
	IP        string    `gorm:"size:50" json:"ip"`
	Language  string    `gorm:"size:10" json:"language"`
	CreatedAt time.Time `json:"created_at"`
}
