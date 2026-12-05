package http

import (
	"github.com/mrmhthegreat/vcards-go/internal/cardview"
	"io/fs"
	"net/http"
	"os"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/mrmhthegreat/vcards-go/internal/config"
	"github.com/mrmhthegreat/vcards-go/internal/payments"
	"github.com/mrmhthegreat/vcards-go/internal/services"
	"github.com/mrmhthegreat/vcards-go/internal/templates"
)

// App bundles every dependency the handlers need — the Go equivalent of
// Laravel's service container bindings.
type App struct {
	DB        *gorm.DB
	Cfg       *config.Config
	Renderer  *Renderer
	Auth      *services.AuthService
	Cards     *services.VcardService
	Analytics *services.AnalyticsService
	Subs      *services.SubscriptionService
	Payments  *services.PaymentService
	Apts      *services.AppointmentService
	Mailer    services.Mailer
	Registry  *payments.Registry
	CardViews *cardview.Registry
}

// appDB exposes the gorm handle to middleware injected into the context.
func appDB(app *App) *gorm.DB { return app.DB }

type fallbackFS struct {
	disk     http.FileSystem
	embedded http.FileSystem
}

func (f *fallbackFS) Open(name string) (http.File, error) {
	if f.disk != nil {
		file, err := f.disk.Open(name)
		if err == nil {
			return file, nil
		}
	}
	return f.embedded.Open(name)
}

// NewRouter wires all routes. The route table mirrors the original
// routes/web.php + routes/api.php for the implemented feature set.
func NewRouter(app *App) *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())
	r.MaxMultipartMemory = 8 << 20

	store := cookie.NewStore([]byte(app.Cfg.SessionKey))
	store.Options(sessions.Options{Path: "/", MaxAge: 60 * 60 * 24 * 30, HttpOnly: true})
	r.Use(sessions.Sessions("vcards_session", store))

	// inject deps + session/flash/csrf/user loading on every request
	r.Use(func(c *gin.Context) {
		c.Set("db", appDB(app))
		c.Next()
	}, AffiliateRefMiddleware(), LoadUser(), CSRF())

	// embedded assets, the ported original public/ tree (1:1 card
	// templates CSS/JS/images) and runtime uploads
	assets, err := fs.Sub(templates.Static, "static")
	if err != nil {
		panic(err)
	}
	embeddedFS := http.FS(assets)
	var assetFS http.FileSystem = embeddedFS

	if st, err := os.Stat("public/assets"); err == nil && st.IsDir() {
		// disk copy of the original public/ tree (1:1 card assets) with
		// fallback to embedded assets (app.css, app.js, themes, etc.)
		assetFS = &fallbackFS{
			disk:     gin.Dir("public/assets", false),
			embedded: embeddedFS,
		}
		r.Static("/front", "public/front")
		r.Static("/css", "public/css")
		r.Static("/img", "public/img")
		r.Static("/fonts", "public/assets/fonts") // some card CSS links /fonts/… directly
		r.StaticFile("/sw.js", "public/sw.js")
		r.StaticFile("/logo.png", "public/logo.png")
		r.StaticFile("/favicon.ico", "public/favicon.ico")
		r.StaticFile("/messages.js", "public/messages.js")
		r.Static("/pwa", "public/pwa")
	}
	r.StaticFS("/assets", assetFS)
	r.StaticFS("/public/assets", assetFS)
	r.Static("/uploads", app.Cfg.UploadDir)

	// ------------------------------------------------------------------
	// front site (HomeController)
	// ------------------------------------------------------------------
	front := r.Group("/")
	{
		front.GET("", app.Home)
		front.GET("/pricing", app.Pricing)
		front.GET("/faq", app.FAQ)
		front.GET("/blog", app.BlogList)
		front.GET("/blog/:slug", app.BlogShow)
		front.GET("/page/:slug", app.CustomPage)
		front.GET("/contact", app.ContactForm)
		front.POST("/contact", app.ContactSubmit)
		front.POST("/email-sub", app.SubscribeEmail)
		front.GET("/change-language", app.ChangeLanguage)
		front.GET("/check-email/:email", app.CheckEmail)
	}

	// auth (AuthController)
	auth := r.Group("/")
	{
		auth.GET("/login", app.ShowLogin)
		auth.POST("/login", app.Login)
		auth.GET("/register", app.ShowRegister)
		auth.POST("/register", app.Register)
		auth.GET("/logout", app.Logout)
		auth.GET("/forgot-password", app.ShowForgot)
		auth.POST("/forgot-password", app.SendResetLink)
		auth.GET("/reset-password/:token", app.ShowReset)
		auth.POST("/reset-password", app.DoReset)
	}

	// user dashboard (DashboardController + VcardController)
	dash := r.Group("/dashboard")
	dash.Use(RequireAuth())
	{
		dash.GET("", app.DashboardIndex)
		dash.GET("/profile", app.ShowProfile)
		dash.POST("/profile", app.UpdateProfile)
		dash.POST("/change-password", app.ChangePassword)

		dash.GET("/cards", app.CardsList)
		dash.GET("/cards/create", app.CardCreateForm)
		dash.POST("/cards/create", app.CardCreate)
		dash.GET("/cards/:id", app.CardEditForm)
		dash.POST("/cards/:id", app.CardUpdate)
		dash.POST("/cards/:id/status", app.CardToggleStatus)
		dash.POST("/cards/:id/delete", app.CardDelete)
		dash.GET("/cards/:id/qr", app.CardQRPage)

		// sections (mirrors /dashboard/vcard/{card}/... tabs of the original)
		dash.GET("/cards/:id/services", app.SectionServices)
		dash.POST("/cards/:id/services", app.SaveService)
		dash.POST("/cards/:id/services/:sid/delete", app.DeleteService)
		dash.GET("/cards/:id/products", app.SectionProducts)
		dash.POST("/cards/:id/products", app.SaveProduct)
		dash.POST("/cards/:id/products/:pid/delete", app.DeleteProduct)
		dash.GET("/cards/:id/gallery", app.SectionGallery)
		dash.POST("/cards/:id/gallery", app.SaveGalleryImage)
		dash.POST("/cards/:id/gallery/:gid/delete", app.DeleteGalleryImage)
		dash.GET("/cards/:id/blogs", app.SectionBlogs)
		dash.POST("/cards/:id/blogs", app.SaveBlog)
		dash.POST("/cards/:id/blogs/:bid/delete", app.DeleteBlog)
		dash.GET("/cards/:id/testimonials", app.SectionTestimonials)
		dash.POST("/cards/:id/testimonials", app.SaveTestimonial)
		dash.POST("/cards/:id/testimonials/:tid/delete", app.DeleteTestimonial)
		dash.GET("/cards/:id/links", app.SectionLinks)
		dash.POST("/cards/:id/links", app.SaveLink)
		dash.POST("/cards/:id/links/:lid/delete", app.DeleteLink)
		dash.GET("/cards/:id/social", app.SectionSocial)
		dash.POST("/cards/:id/social", app.SaveSocial)
		dash.GET("/cards/:id/hours", app.SectionHours)
		dash.POST("/cards/:id/hours", app.SaveHours)
		dash.GET("/cards/:id/enquiries", app.SectionEnquiries)
		dash.POST("/cards/:id/enquiries/:eid/delete", app.DeleteEnquiry)
		dash.GET("/cards/:id/analytics", app.CardAnalytics)

		// appointments (AppointmentController + ScheduleAppointmentController)
		dash.GET("/cards/:id/appointments", app.SectionAppointments)
		dash.POST("/cards/:id/appointments", app.SaveAppointments)
		dash.POST("/appointments/:id/status", app.AppointmentStatus)
		dash.GET("/appointments/:id/ics", app.AppointmentICS)

		// whatsapp stores (WhatsAppStoreController)
		dash.GET("/store", app.StoresList)
		dash.GET("/store/create", app.StoreCreateForm)
		dash.POST("/store/create", app.StoreCreate)
		dash.GET("/store/:id", app.StoreEditForm)
		dash.POST("/store/:id", app.StoreUpdate)
		dash.POST("/store/:id/status", app.StoreToggle)
		dash.POST("/store/:id/delete", app.StoreDelete)
		dash.GET("/store/:id/products", app.StoreProducts)
		dash.POST("/store/:id/products", app.StoreSaveProduct)
		dash.POST("/store/:id/products/:pid/delete", app.StoreDeleteProduct)
		dash.GET("/store/:id/categories", app.StoreCategories)
		dash.POST("/store/:id/categories", app.StoreSaveCategory)
		dash.POST("/store/:id/categories/:cid/delete", app.StoreDeleteCategory)
		dash.GET("/store/:id/orders", app.StoreOrders)
		dash.POST("/store/:id/orders/:oid/status", app.StoreOrderStatus)

		// NFC orders (NfcOrderController)
		dash.GET("/nfc", app.MyNfcOrders)
		dash.POST("/nfc/:id/cancel", app.NfcOrderCancel)

		// affiliate (AffiliationController + AffiliationWithdrawController)
		dash.GET("/affiliate", app.AffiliateOverview)
		dash.POST("/affiliate/withdraw", app.AffiliateWithdraw)

		// subscription (SubscriptionController)
		dash.GET("/subscription", app.ManageSubscription)
		dash.GET("/subscription/checkout/:planID", app.CheckoutStart)
	}

	// payment callbacks (StripeController / RazorpayController)
	pay := r.Group("/payment")
	{
		pay.GET("/stripe/success", app.StripeSuccess)
		pay.POST("/razorpay/verify", app.RazorpayVerify)
		pay.GET("/cancel", app.PaymentCancel)
		pay.GET("/simulated/:txn", app.SimulatedPage)
		pay.POST("/simulated/:txn/approve", app.SimulatedApprove)
		pay.POST("/simulated/:txn/cancel", app.SimulatedCancel)
	}

	// admin area (sadmin controllers)
	admin := r.Group("/admin")
	admin.Use(RequireAuth(), RequireAdmin())
	{
		admin.GET("", app.AdminIndex)
		admin.GET("/users", app.AdminUsers)
		admin.POST("/users/:id/toggle", app.AdminUserToggle)
		admin.POST("/users/:id/delete", app.AdminUserDelete)
		admin.GET("/cards", app.AdminCards)
		admin.POST("/cards/:id/toggle", app.AdminCardToggle)
		admin.POST("/cards/:id/delete", app.AdminCardDelete)
		admin.GET("/plans", app.AdminPlans)
		admin.GET("/plans/create", app.AdminPlanForm)
		admin.GET("/plans/:id/edit", app.AdminPlanForm)
		admin.POST("/plans/save", app.AdminPlanSave)
		admin.POST("/plans/:id/delete", app.AdminPlanDelete)
		admin.GET("/transactions", app.AdminTransactions)
		admin.POST("/transactions/:txn/approve", app.AdminTxApprove)
		admin.POST("/transactions/:txn/reject", app.AdminTxReject)
		admin.GET("/enquiries", app.AdminEnquiries)
		admin.POST("/enquiries/:id/read", app.AdminEnquiryRead)
		admin.POST("/enquiries/:id/delete", app.AdminEnquiryDelete)
		admin.GET("/settings", app.AdminSettings)
		admin.POST("/settings", app.AdminSettingsSave)
		admin.GET("/cms/:section", app.AdminCMS)
		admin.POST("/cms/:section/save", app.AdminCMSSave)
		admin.POST("/cms/:section/:id/delete", app.AdminCMSDelete)

		// v14 features: appointments / stores / NFC / affiliates
		admin.GET("/appointments", app.AdminAppointments)
		admin.POST("/appointments/:id/delete", app.AdminAppointmentDelete)
		admin.GET("/stores", app.AdminStores)
		admin.POST("/stores/:id/toggle", app.AdminStoreToggle)
		admin.GET("/nfc", app.AdminNfcOrders)
		admin.GET("/nfc/cards", app.AdminNfcCards)
		admin.POST("/nfc/cards", app.AdminNfcCardSave)
		admin.POST("/nfc/cards/:id/delete", app.AdminNfcCardDelete)
		admin.POST("/nfc/orders/:id/status", app.AdminNfcOrderStatus)
		admin.GET("/affiliates", app.AdminAffiliates)
		admin.POST("/affiliates/:id/approve", app.AdminWithdrawApprove)
		admin.POST("/affiliates/:id/reject", app.AdminWithdrawReject)
	}

	// public card (the /{urlAlias} catch-all of the original)
	r.GET("/check-url-alias-available/:alias", app.CheckAlias)
	// the shared vcard JS asks whether to show the newsletter pop-up; this
	// build has none, so always answer "no".
	r.GET("/get-cookie", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"success": false}) })
	r.GET("/health", app.Health)
	r.GET("/nfc", app.NfcLanding)
	r.POST("/nfc/order", app.NfcOrderSubmit)
	r.GET("/store/:slug", app.PublicStore)
	r.GET("/store/:slug/checkout.png", app.StoreCheckoutQR)
	r.POST("/store/:slug/order", app.PublicStoreOrder)
	r.GET("/:alias", app.PublicCard)
	r.GET("/products/:id/:alias", app.CardProducts)
	r.GET("/language/:languageName/:alias", app.CardLanguageSwitch)
	// vcard11 multipage + blog single + privacy/term (VcardController::show)
	r.GET("/:alias/:sub", app.CardSubPage)
	r.GET("/:alias/:sub/:id", app.CardSubPage)
	r.POST("/:alias/unlock", app.CardUnlock)
	r.GET("/:alias/qr.png", app.CardQR)
	r.GET("/:alias/vcf", app.CardVCF)
	r.POST("/:alias/enquiry", app.CardEnquiry)
	r.GET("/:alias/appointments/dates", app.AppointmentDates)
	r.GET("/:alias/appointments/slots", app.AppointmentSlots)
	r.POST("/:alias/appointments", app.AppointmentBook)
	r.NoRoute(app.Static404)

	// ------------------------------------------------------------------
	// API v1 (routes/api.php, Sanctum token auth)
	// ------------------------------------------------------------------
	api := r.Group("/api/v1")
	{
		api.POST("/auth/register", app.APIRegister)
		api.POST("/auth/login", app.APILogin)
		api.POST("/auth/logout", app.APILogout)

		api.GET("/plans", app.APIListPlans)
		api.GET("/templates", app.APIListTemplates)
		api.GET("/public/cards/:alias", app.APIPublicCard)

		authed := api.Group("")
		authed.Use(APIToken())
		{
			authed.GET("/me", app.APIMe)
			authed.PUT("/me", app.APIUpdateMe)
			authed.GET("/tokens", app.APIListTokens)
			authed.POST("/tokens", app.APICreateToken)
			authed.DELETE("/tokens/:id", app.APIDeleteToken)

			authed.GET("/cards", app.APIListCards)
			authed.POST("/cards", app.APICreateCard)
			authed.GET("/cards/:id", app.APIGetCard)
			authed.PUT("/cards/:id", app.APIUpdateCard)
			authed.DELETE("/cards/:id", app.APIDeleteCard)
			authed.GET("/cards/:id/analytics", app.APICardAnalytics)
			authed.GET("/cards/:id/enquiries", app.APICardEnquiries)

			adminAPI := authed.Group("/admin")
			adminAPI.Use(RequireAdminAPI())
			{
				adminAPI.GET("/users", app.APIAdminUsers)
				adminAPI.GET("/stats", app.APIAdminStats)
			}
		}
	}

	return r
}
