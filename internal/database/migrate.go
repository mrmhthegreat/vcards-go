package database

import (
	"log"

	"gorm.io/gorm"

	"github.com/mrmhthegreat/vcards-go/internal/models"
)

// AllModels lists every model that is auto-migrated — the Go equivalent of
// running `php artisan migrate` with the original migration files.
func AllModels() []any {
	return []any{
		&models.Tenant{},
		&models.User{},
		&models.PersonalAccessToken{},
		&models.PasswordReset{},
		&models.Vcard{},
		&models.VcardService{},
		&models.VcardBlog{},
		&models.Testimonial{},
		&models.SocialLink{},
		&models.BusinessHour{},
		&models.CustomLink{},
		&models.GalleryImage{},
		&models.GalleryCategory{},
		&models.Product{},
		&models.ProductCategory{},
		&models.Enquiry{},
		&models.Analytic{},
		&models.Currency{},
		&models.Plan{},
		&models.PlanFeature{},
		&models.Subscription{},
		&models.Transaction{},
		&models.Setting{},
		&models.Template{},
		&models.FrontSlider{},
		&models.FrontTestimonial{},
		&models.FrontFAQ{},
		&models.FrontFeature{},
		&models.Blog{},
		&models.ContactMessage{},
		&models.CustomPage{},
		&models.EmailSubscription{},
		&models.PaymentGatewayModel{},
		// v14 extension features
		&models.Appointment{},
		&models.ScheduleAppointment{},
		&models.Nfc{},
		&models.NfcOrder{},
		&models.AffiliateUser{},
		&models.Withdrawal{},
		&models.StoreTemplate{},
		&models.WhatsAppStore{},
		&models.StoreCategory{},
		&models.StoreProduct{},
		&models.StoreOrder{},
		// 1:1 card template system
		&models.VcardSection{},
		&models.Banner{},
		&models.Iframe{},
		&models.DynamicVcard{},
		&models.VcardPaymentLink{},
		&models.AppointmentDetail{},
		&models.UserSetting{},
		&models.QrcodeEdit{},
	}
}

// Migrate runs AutoMigrate for all models.
func Migrate(db *gorm.DB) error {
	log.Println("running migrations ...")
	if err := db.AutoMigrate(AllModels()...); err != nil {
		return err
	}
	log.Println("migrations complete")
	return nil
}
