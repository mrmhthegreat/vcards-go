package services

import (
	"errors"
	"fmt"
	"strings"

	"gorm.io/gorm"

	"github.com/mrmhthegreat/vcards-go/internal/models"
	"github.com/mrmhthegreat/vcards-go/internal/utils"
)

var (
	ErrCardLimitReached = errors.New("your plan's vCard limit has been reached, please upgrade")
	ErrAliasTaken       = errors.New("this URL alias is already taken or reserved")
)

// VcardService implements card CRUD and plan feature gating.
type VcardService struct{ DB *gorm.DB }

// NewVcardService constructs the service.
func NewVcardService(db *gorm.DB) *VcardService { return &VcardService{DB: db} }

// cardCount returns the number of cards a tenant owns.
func (s *VcardService) cardCount(tenantID string) int64 {
	var n int64
	s.DB.Model(&models.Vcard{}).Where("tenant_id = ?", tenantID).Count(&n)
	return n
}

// CanCreateCard checks the active subscription's card allowance.
// Super admins are always unlimited.
func (s *VcardService) CanCreateCard(user *models.User) error {
	if user.IsSuperAdmin() {
		return nil
	}
	var sub models.Subscription
	err := s.DB.Where("tenant_id = ? AND status = ?", user.TenantID, true).
		Order("ends_at DESC").First(&sub).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrCardLimitReached
	}
	if sub.NoOfVCards != models.UnlimitedVCards && int(s.cardCount(user.TenantID)) >= sub.NoOfVCards {
		return ErrCardLimitReached
	}
	return nil
}

// UniqueAlias proposes an available alias derived from the desired one.
func (s *VcardService) UniqueAlias(desired string) (string, error) {
	base := utils.Slugify(desired)
	if utils.IsReservedAlias(base) {
		base = base + "-card"
	}
	alias := base
	for i := 1; i < 50; i++ {
		var n int64
		s.DB.Model(&models.Vcard{}).Where("url_alias = ?", alias).Count(&n)
		if n == 0 {
			return alias, nil
		}
		alias = fmt.Sprintf("%s-%d", base, i+1)
	}
	return "", ErrAliasTaken
}

// AliasAvailable is the AJAX-style check used by the builder form.
func (s *VcardService) AliasAvailable(alias string) bool {
	alias = utils.Slugify(alias)
	if utils.IsReservedAlias(alias) {
		return false
	}
	var n int64
	s.DB.Model(&models.Vcard{}).Where("url_alias = ?", alias).Count(&n)
	return n == 0
}

// Create builds a card for a tenant after checking the plan limit.
func (s *VcardService) Create(user *models.User, input models.Vcard) (*models.Vcard, error) {
	if err := s.CanCreateCard(user); err != nil {
		return nil, err
	}
	alias, err := s.UniqueAlias(input.URLAlias)
	if err != nil {
		return nil, err
	}
	input.ID = 0
	input.TenantID = user.TenantID
	input.URLAlias = alias
	if input.PrimaryColor == "" {
		input.PrimaryColor = "#6366f1"
	}
	if input.BackgroundColor == "" {
		input.BackgroundColor = "#ffffff"
	}
	if input.TextColor == "" {
		input.TextColor = "#111827"
	}
	if input.FontFamily == "" {
		input.FontFamily = "Poppins"
	}
	if err := s.DB.Create(&input).Error; err != nil {
		return nil, err
	}
	// every card gets a social_links row (1:1 in the original schema)
	social := models.SocialLink{VcardID: input.ID}
	_ = s.DB.Create(&social).Error
	return &input, nil
}

// Update saves builder changes; blank alias keeps the current one.
func (s *VcardService) Update(card *models.Vcard) error {
	if strings.TrimSpace(card.URLAlias) == "" {
		return errors.New("alias is required")
	}
	card.URLAlias = utils.Slugify(card.URLAlias)
	if utils.IsReservedAlias(card.URLAlias) {
		return ErrAliasTaken
	}
	var n int64
	s.DB.Model(&models.Vcard{}).Where("url_alias = ? AND id <> ?", card.URLAlias, card.ID).Count(&n)
	if n > 0 {
		return ErrAliasTaken
	}
	return s.DB.Save(card).Error
}

// Delete removes a card and all of its sections.
func (s *VcardService) Delete(card *models.Vcard) error {
	return s.DB.Transaction(func(tx *gorm.DB) error {
		for _, del := range []struct {
			model  any
			column string
		}{
			{&models.VcardService{}, "vcard_id"},
			{&models.VcardBlog{}, "vcard_id"},
			{&models.Testimonial{}, "vcard_id"},
			{&models.SocialLink{}, "vcard_id"},
			{&models.BusinessHour{}, "vcard_id"},
			{&models.CustomLink{}, "vcard_id"},
			{&models.GalleryImage{}, "vcard_id"},
			{&models.GalleryCategory{}, "vcard_id"},
			{&models.Product{}, "vcard_id"},
			{&models.ProductCategory{}, "vcard_id"},
			{&models.Enquiry{}, "vcard_id"},
			{&models.Analytic{}, "vcard_id"},
		} {
			if err := tx.Where(del.column+" = ?", card.ID).Delete(del.model).Error; err != nil {
				return err
			}
		}
		return tx.Delete(card).Error
	})
}

// OwnedBy loads a card and verifies it belongs to the given user (tenant).
func (s *VcardService) OwnedBy(user *models.User, id uint) (*models.Vcard, error) {
	var card models.Vcard
	if err := s.DB.First(&card, id).Error; err != nil {
		return nil, ErrNotFound
	}
	if !user.IsSuperAdmin() && card.TenantID != user.TenantID {
		return nil, ErrNotFound
	}
	return &card, nil
}

// ListForUser returns the tenant's cards newest first.
func (s *VcardService) ListForUser(user *models.User) []models.Vcard {
	cards := []models.Vcard{}
	q := s.DB.Order("created_at DESC")
	if !user.IsSuperAdmin() {
		q = q.Where("tenant_id = ?", user.TenantID)
	}
	q.Find(&cards)
	return cards
}

// FindByAlias loads a public card with every section preloaded.
func (s *VcardService) FindByAlias(alias string) (*models.Vcard, error) {
	var card models.Vcard
	err := s.DB.Preload("Services").Preload("Blogs").Preload("Testimonials").
		Preload("SocialLink").Preload("BusinessHours").Preload("CustomLinks").
		Preload("GalleryImages").Preload("Products").
		Where("url_alias = ?", strings.ToLower(alias)).First(&card).Error
	if err != nil {
		return nil, ErrNotFound
	}
	return &card, nil
}

// FeatureAllowed reports whether the tenant's active plan allows a feature
// (plan_features gating ported from the original PlanFeature model).
func (s *VcardService) FeatureAllowed(user *models.User, feature string) bool {
	if user.IsSuperAdmin() || user.TenantID == "" {
		return true
	}
	var sub models.Subscription
	if err := s.DB.Where("tenant_id = ? AND status = ?", user.TenantID, true).
		Order("ends_at DESC").First(&sub).Error; err != nil {
		return false
	}
	var pf models.PlanFeature
	if err := s.DB.Where("plan_id = ?", sub.PlanID).First(&pf).Error; err != nil {
		return false
	}
	switch feature {
	case "products_services":
		return pf.ProductsServices
	case "testimonials":
		return pf.Testimonials
	case "hide_branding":
		return pf.HideBranding
	case "enquiry_form":
		return pf.EnquiryForm
	case "social_links":
		return pf.SocialLinks
	case "password":
		return pf.PasswordProtect
	case "custom_css":
		return pf.CustomCSS
	case "custom_js":
		return pf.CustomJS
	case "custom_fonts":
		return pf.CustomFonts
	case "gallery":
		return pf.Gallery
	case "analytics":
		return pf.Analytics
	case "blog":
		return pf.Blog
	case "seo":
		return pf.SEO
	case "appointments":
		return pf.Appointments
	case "whatsapp_store":
		return pf.WhatsAppStore
	case "affiliation":
		return pf.Affiliation
	default:
		return false
	}
}

// StatsForTenant aggregates dashboard numbers for a tenant.
type TenantStats struct {
	Cards        int64
	Views        int64
	Enquiries    int64
	ActivePlan   *models.Plan
	Subscription *models.Subscription
}

// Stats builds the dashboard summary.
func (s *VcardService) Stats(user *models.User) TenantStats {
	stats := TenantStats{}
	scope := s.DB
	if !user.IsSuperAdmin() {
		scope = scope.Where("tenant_id = ?", user.TenantID)
	}
	scope.Model(&models.Vcard{}).Count(&stats.Cards)

	s.DB.Model(&models.Analytic{}).
		Joins("JOIN vcards ON vcards.id = analytics.vcard_id").
		Where("vcards.tenant_id = ?", user.TenantID).Count(&stats.Views)

	s.DB.Model(&models.Enquiry{}).
		Joins("JOIN vcards ON vcards.id = enquiries.vcard_id").
		Where("vcards.tenant_id = ?", user.TenantID).Count(&stats.Enquiries)

	if sub, plan, err := NewSubscriptionService(s.DB).Active(user); err == nil {
		stats.Subscription = sub
		stats.ActivePlan = plan
	}
	return stats
}
