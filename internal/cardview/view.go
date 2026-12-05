// Package cardview renders the public vCard pages using the 1:1 ports of the
// original Blade templates (see internal/templates/cardviews). The structs
// below expose exactly the fields the converted templates reference; names
// follow the original PHP columns (snake_case -> CamelCase).
package cardview

import (
	"html/template"
)

// View is the single data object handed to every converted card template.
// It mirrors the compact() list of VcardController::show() in the original.
type View struct {
	V *V

	MS       Sections // vcard_sections row (value type: zero = all off)
	MSExists bool     // whether a managesection row exists at all

	Setting        AppSettings // super-admin settings
	UserSetting    UserSettings
	Currency       *Currency
	BDT            []BDTRow // business days/time precomputed for the week format
	BlogSingle     *Blog
	Appt           *ApptDetail
	Banner         *Banner
	Iframes        []Iframe
	Dynamic        *Dynamic
	CustomLinks    []CustomLink
	PaymentLinks   []PaymentLink
	Stores         []Store
	PaymentMethods []string

	SocialLinks []template.HTML // prebuilt <a> rows (getSocialLink)
	SocialIcons []template.HTML
	Languages   []Lang
	CustomQR    CustomQR
	QRColor     QRColor
	Animations  []Animation

	ApptServices       []Service // services with amount (paid bookings)
	ApptOptionsAll     []Option
	ApptOptionsEnabled []Option
	ProductPayOptions  []Option

	LastService *Service // PHP loop-leak: last service shown in product loop (vcard11)
	CoverClass  string
	LocParts    []string
	LocLang     string

	R     Routes
	Feat  Features
	ReqIs ReqIs

	// scalars
	AppURL, AppName, AppFavicon, AppLogo, VcardFavicon string
	CardURL, CardURLFull, ProductURL, PrivacyURL       string
	IsCustomDomain                                     bool
	V11ContactURL, V11BlogURL                          string
	V11PrivacyURL, V11TermURL                          string
	Auth                                               bool
	AuthUserID, AuthName, AuthEmail, AuthContact       string
	CSRF, LangSession                                  string
	TodayWeek                                          string
	QRCustomSvg                                        template.HTML
	HasActiveSub                                       *SubInfo
	// SocialIcons ports getSocialLinkIcon(): prebuilt icon HTML rows

	GatewaysOn                                 bool
	RazorpayKey, ManualPaymentGuide, StripeKey string
	UserCurrencyIcon                           string
	PWAEnabled                                 int
	PWAIcon                                    string
	InquiryEnabled                             int
	ContactRequestEnabled                      int
	DatetimeMethod                             int
	HideDecimal                                int
	DefaultCountryCode                         string
	PasswordUnlocked                           bool
	Now                                        string
}

// V exposes every $vcard->field the templates touch.
type V struct {
	ID                                 uint
	UrlAlias                           string
	Name                               string
	Occupation                         string
	FirstName, LastName                string
	Email, Phone                       string
	AlternativeEmail, AlternativePhone string
	AlternativeRegionCode              string
	RegionCode                         string
	Location                           string
	Company                            string
	JobTitle                           string
	Dob                                string
	DobIcon                            string
	Description                        string

	TemplateID     uint
	Status         bool
	Password       string
	Branding       int
	FontFamily     string
	FontSize       string
	CustomCss      string
	CustomJs       string
	CoverType      int // 0 image 1 video 2 youtube
	CoverImageType int
	CoverUrl       string
	ProfileUrl     string
	YoutubeLink    string

	LocationType     int
	LocationUrl      string
	LocationEmbedTag string

	MetaDescription string
	MetaKeyword     string
	SiteTitle       string
	HomeTitle       string

	DefaultLanguage string
	LanguageEnable  int
	WeekFormat      int
	IsVerified      int
	MadeBy          string
	MadeByUrl       string
	GoogleAnalytics string

	EnableAffiliation     int
	EnableContact         int
	EnableDownloadQrCode  int
	EnableEnquiryForm     int
	ShowProductEnquiryBtn int
	ShowServiceEnquiryBtn int
	ShowQrCode            int
	QrCodeDownloadSize    int
	ServicesSliderView    int
	HideStickybar         int
	WhatsappShare         int

	PrivacyPolicy string
	TermCondition string

	// builder colour choices (Vcard.primary_color / background_color /
	// text_color). The Studio templates honour these; the ported Laravel
	// templates predate them and ignore them.
	PrimaryColor, BackgroundColor, TextColor string

	// relations (loaded)
	Services         []Service
	Blogs            []Blog
	BlogsReversed    []Blog
	Testimonials     []Testimonial
	Gallery          []GalleryFile
	BusinessHours    []BusinessHour
	AppointmentHours []BusinessHour
	SocialLink       *SocialLink
	Products         []Product
	PaymentLinks     []PaymentLink
	User             *Owner
	InstagramEmbed   *Embed
	LinkedinEmbed    *Embed
	Iframes          []Iframe
	DynamicVcard     *Dynamic
	GroupedGallery   []GalleryGroup
	QRMediaURL       string
	HasContactData   bool

	DefaultLangISO  string
	DefaultLangName string
	DeaultLanguage  string // original's typo column, kept for fidelity
}

type Owner struct {
	ID            uint
	AffiliateCode string
	MadeBy        string
}

// Sections mirrors vcard_sections (managesection).
type Sections struct {
	Header                string
	ContactList           string
	Services              string
	Products              string
	Galleries             string
	Blogs                 string
	Map                   string
	Testimonials          string
	BusinessHours         string
	Appointments          string
	Iframe                string
	Banner                string
	InstaEmbed            string
	LinkedinEmbed         string
	PaymentLink           string
	WhatsappStore         string
	OneSignalNotification string
	NewsLatterPopup       string
}

type AppSettings struct {
	AppName string
}

type UserSettings struct {
	StripeKey                          string
	ManualPaymentGuide                 string
	WhatsappShare                      string
	HideStickybar                      string
	AskDetailsBeforeDownloadingContact int
	EnableAffiliation                  int
}

type Currency struct {
	CurrencyCode   string
	CurrencyIcon   string
	CurrencySymbol string
}

type BDTRow struct {
	Key  int
	Day  string // mon..sun
	Time string // "09:00 - 17:00" or "" when closed
}

type Blog struct {
	ID          uint
	Title       string
	Description string
	BlogIcon    string
	CreatedAt   string
	BlogURL     string
	ShortDesc   string
	ShortTitle  string
}

type ApptDetail struct {
	IsPaid int
	Price  float64
}

type Banner struct {
	URL          string
	Title        string
	Description  string
	BannerButton string
}

type Iframe struct {
	Url string
}

type Dynamic struct {
	PrimaryColor         string
	BackColor            string
	BackSecondsColor     string
	ButtonTextColor      string
	TextLabelColor       string
	TextDescriptionColor string
	StickyBar            int
	ButtonStyle          string
	CardsBack            string
	SocialIconColor      string
}

type CustomLink struct {
	LinkName     string
	Link         string
	ButtonColor  string
	ButtonType   string
	OpenNewTab   int
	ShowAsButton int
}

type PaymentLink struct {
	Label       string
	Description string
	DisplayType int
	IconURL     string
	LinkURL     string
	IsImageType bool
}

type Store struct {
	Name string
	Slug string
}

type Service struct {
	ID          uint
	Name        string
	Description string
	ServiceIcon string
	ServiceUrl  string
	Amount      float64
}

type Testimonial struct {
	Name        string
	Description string
	ImageUrl    string
}

type GalleryFile struct {
	GalleryImage string
	Link         string
	Type         int // 0 image 2 file 3 video 4 audio
	CategoryName string
	Ext          string
}

type GalleryGroup struct {
	Category string
	Items    []GalleryFile
}

type Product struct {
	ID          uint
	Name        string
	Description string
	Price       float64
	ProductIcon string
	ProductUrl  string
	CoverUrl    string
	CurrencyId  uint
	Currency    *Currency
	StoreName   string
	UrlAlias    string
	Media       []Media
}

type Media struct {
	URL string
}

type BusinessHour struct {
	DayOfWeek int
	StartTime string
	EndTime   string
}

type SocialLink struct {
	Facebook    string
	Twitter     string
	Instagram   string
	LinkedIn    string
	Youtube     string
	WhatsApp    string
	Pinterest   string
	Reddit      string
	Tumblr      string
	Website     string
	SocialLinks string // raw social_links json column
}

type Embed struct {
	Embedtag string
}

type Lang struct {
	IsoCode   string
	Name      string
	ImageUrl  string
	FlagImage string
	HasMedia  bool
}

type Animation struct {
	Top       string
	Left      string
	Size      string
	Animation string
}

type CustomQR struct {
	ApplySetting bool
	Style        string
	EyeStyle     string
}

type QRColor struct {
	QRColor         RGB
	BackgroundColor RGB
}

type RGB struct {
	R, G, B int
}

type Option struct {
	Value string
	Label string
}

// SubInfo exposes $currentSubs->plan->plan_feature->... to the templates.
type SubInfo struct {
	Plan *PlanInfo
}

type PlanInfo struct {
	PlanFeature *PlanFeatures
}

type PlanFeatures struct {
	Affiliation bool
	EnquiryForm bool
	QRCode      bool
}

// SocialIcon is one row of getSocialLinkIcon().
type SocialIcon struct {
	Icon template.HTML
}

// Routes precomputes every route() URL the templates reference.
type Routes struct {
	AddContact             string
	AppointmentStore       string
	AppointmentStoreV11    string
	SessionTime            string
	ContactRequestStore    string
	EnquiryStore           string
	PaypalInit             string
	Register               string
	ShowProducts           string
	CheckPassword          string
	ShowBlog               string
	ShowBlogSingle         string
	ShowPrivacy            string
	WhatsappStore          string
	RazorpayProductSuccess string
	PortfolioSingle        string
	PortfolioSingle2       string
	BuyProduct             string
	SubscribeEmail         string
	CardShow               string
}

// AdvancedFeat carries the plan's "advanced" switches that templates read as
// $.Feat.Advanced.HideBranding.
type AdvancedFeat struct {
	HideBranding bool
}

// Features mirrors checkFeature() plan gating.
type Features struct {
	SEO               bool
	Password          bool
	CustomFonts       bool
	Advanced          *AdvancedFeat // nil when the plan has no advanced options
	AdvancedCustomCss bool
	AdvancedCustomJs  bool
	AdvancedPassword  bool
	SocialLinks       bool
	CustomLinks       bool
	BusinessHours     bool
	Blog              bool
	Testimonials      bool
	Products          bool
	Gallery           bool
	Iframes           bool
	Appointments      bool
	InstaEmbed        bool
	LinkedinEmbed     bool
	PaymentLink       bool
	Services          bool
}

type ReqIs struct {
	Index   bool
	Blog    bool
	Contact bool
	Privacy bool
	Term    bool
}

// CARD_TEMPLATES is the seeder catalogue (name, preview image path) in the
// exact original TemplatesSeeder order; the row ID is the slice index + 1.
var CARD_TEMPLATES = []struct{ Name, Path string }{
	{"vcard1", "assets/img/templates/vcard1.png"},
	{"vcard2", "assets/img/templates/vcard2.png"},
	{"vcard3", "assets/img/templates/vcard3.png"},
	{"vcard4", "assets/img/templates/vcard4.png"},
	{"vcard5", "assets/img/templates/vcard5.png"},
	{"vcard6", "assets/img/templates/vcard6.png"},
	{"vcard7", "assets/img/templates/vcard7.png"},
	{"vcard8", "assets/img/templates/vcard8.png"},
	{"vcard9", "assets/img/templates/vcard9.png"},
	{"vcard10", "assets/img/templates/vcard10.png"},
	{"vcard11", "assets/img/templates/vcard11.png"},
	{"vcard12", "assets/img/new_vcard_templates/vcard12.png"},
	{"vcard13", "assets/img/new_vcard_templates/vcard13.png"},
	{"vcard14", "assets/img/new_vcard_templates/vcard14.png"},
	{"vcard15", "assets/img/new_vcard_templates/vcard15.png"},
	{"vcard16", "assets/img/new_vcard_templates/vcard16.png"},
	{"vcard17", "assets/img/templates/vcard17.png"},
	{"vcard18", "assets/img/new_vcard_templates/vcard18.png"},
	{"vcard19", "assets/img/new_vcard_templates/vcard19.png"},
	{"vcard20", "assets/img/new_vcard_templates/vcard20.png"},
	{"vcard21", "assets/img/new_vcard_templates/vcard21.png"},
	{"vcard22", "assets/img/new_vcard_templates/vcard22.png"},
	{"vcard23", "assets/img/new_vcard_templates/vcard23.png"},
	{"vcard24", "assets/img/new_vcard_templates/vcard24.png"},
	{"vcard25", "assets/img/new_vcard_templates/vcard25.png"},
	{"vcard26", "assets/img/new_vcard_templates/vcard26.png"},
	{"vcard27", "assets/img/new_vcard_templates/vcard27.png"},
	{"vcard28", "assets/img/new_vcard_templates/vcard28.png"},
	{"vcard29", "assets/img/new_vcard_templates/vcard29.png"},
	{"vcard30", "assets/img/new_vcard_templates/vcard30.png"},
	{"vcard31", "assets/img/new_vcard_templates/vcard31.png"},
	{"vcard32", "assets/img/new_vcard_templates/vcard32.png"},
	{"vcard33", "assets/img/new_vcard_templates/vcard33.png"},
	{"vcard34", "assets/img/new_vcard_templates/vcard34.png"},
	{"vcard35", "assets/img/new_vcard_templates/vcard35.png"},
	{"vcard36", "assets/img/new_vcard_templates/vcard36.png"},
	{"vcard37", "assets/img/new_vcard_templates/vcard37.png"},
	{"vcard38", "assets/img/new_vcard_templates/vcard38.png"},
	{"oldVcard12", "assets/img/old_vcard_templates/vcard12.png"},
	{"oldVcard13", "assets/img/old_vcard_templates/vcard13.png"},
	{"oldVcard14", "assets/img/old_vcard_templates/vcard14.png"},
	{"oldVcard15", "assets/img/old_vcard_templates/vcard15.png"},
	{"oldVcard16", "assets/img/old_vcard_templates/vcard16.png"},
	{"oldVcard17", "assets/img/old_vcard_templates/vcard17.png"},
	{"oldVcard18", "assets/img/old_vcard_templates/vcard18.png"},
	{"oldVcard19", "assets/img/old_vcard_templates/vcard19.png"},
	{"oldVcard20", "assets/img/old_vcard_templates/vcard20.png"},
	{"oldVcard21", "assets/img/old_vcard_templates/vcard21.png"},
	{"oldVcard22", "assets/img/old_vcard_templates/vcard22.png"},
	{"oldVcard23", "assets/img/old_vcard_templates/vcard23.png"},
	{"oldVcard24", "assets/img/old_vcard_templates/vcard24.png"},
	{"oldVcard25", "assets/img/old_vcard_templates/vcard25.png"},
	{"oldVcard26", "assets/img/old_vcard_templates/vcard26.png"},
	{"oldVcard27", "assets/img/old_vcard_templates/vcard27.png"},
	{"oldVcard28", "assets/img/old_vcard_templates/vcard28.png"},
	{"oldVcard29", "assets/img/old_vcard_templates/vcard29.png"},
	{"oldVcard30", "assets/img/old_vcard_templates/vcard30.png"},
	{"oldVcard31", "assets/img/old_vcard_templates/vcard31.png"},
	{"oldVcard32", "assets/img/old_vcard_templates/vcard32.png"},
	{"oldVcard33", "assets/img/old_vcard_templates/vcard33.png"},
	{"oldVcard34", "assets/img/old_vcard_templates/vcard34.png"},
	{"oldVcard35", "assets/img/old_vcard_templates/vcard35.png"},
	{"oldVcard36", "assets/img/old_vcard_templates/vcard36.png"},
	{"oldVcard37", "assets/img/old_vcard_templates/vcard37.png"},
	{"vcard39", "assets/img/new_vcard_templates/vcard39.png"},
	{"vcard40", "assets/img/new_vcard_templates/vcard40.png"},
	{"vcard41", "assets/img/new_vcard_templates/vcard41.png"},
	{"vcard42", "assets/img/new_vcard_templates/vcard42.png"},
	// Studio family: one shared body, eight looks (see templates/cardviews/partials/studio.tmpl)
	{"vcard43", "assets/img/studio/vcard43.png"},
	{"vcard44", "assets/img/studio/vcard44.png"},
	{"vcard45", "assets/img/studio/vcard45.png"},
	{"vcard46", "assets/img/studio/vcard46.png"},
	{"vcard47", "assets/img/studio/vcard47.png"},
	{"vcard48", "assets/img/studio/vcard48.png"},
	{"vcard49", "assets/img/studio/vcard49.png"},
	{"vcard50", "assets/img/studio/vcard50.png"},
}

// ANIMATIONS ports the static $animations table used by template 34.
var ANIMATIONS = []Animation{
	{"5%", "2%", "40px", "zoomOut 5s ease-in-out infinite"},
	{"25%", "2%", "70px", "zoomIn"},
	{"45%", "2%", "50px", "zoomOut"},
	{"65%", "2%", "80px", "zoomIn"},
	{"85%", "2%", "60px", "zoomOut"},
	{"10%", "14%", "70px", "zoomIn"},
	{"30%", "14%", "40px", "zoomOut"},
	{"50%", "14%", "80px", "zoomIn"},
	{"70%", "14%", "50px", "zoomOut"},
	{"90%", "14%", "70px", "zoomIn"},
	{"5%", "25%", "40px", "zoomOut"},
	{"25%", "25%", "70px", "zoomIn"},
	{"45%", "25%", "50px", "zoomOut"},
	{"65%", "25%", "80px", "zoomIn"},
	{"85%", "25%", "60px", "zoomOut"},
	{"5%", "71%", "40px", "zoomIn"},
	{"25%", "71%", "70px", "zoomOut"},
	{"45%", "71%", "50px", "zoomIn"},
	{"65%", "71%", "80px", "zoomOut"},
	{"85%", "71%", "60px", "zoomIn"},
	{"10%", "82%", "70px", "zoomOut"},
	{"30%", "82%", "40px", "zoomIn"},
	{"50%", "82%", "80px", "zoomOut"},
	{"70%", "82%", "50px", "zoomIn"},
	{"90%", "82%", "70px", "zoomOut"},
	{"5%", "94%", "40px", "zoomIn"},
	{"25%", "94%", "70px", "zoomOut"},
	{"45%", "94%", "50px", "zoomIn"},
	{"65%", "94%", "80px", "zoomOut"},
	{"85%", "94%", "60px", "zoomIn"},
}
