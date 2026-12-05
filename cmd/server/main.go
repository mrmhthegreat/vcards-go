// Command server is the single entrypoint of the vCards Go edition — the
// counterpart of Laravel's public/index.php + artisan bootstrap. It loads
// configuration, connects the database, runs migrations, seeds baseline
// data on first boot and starts the Gin HTTP server.
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/mrmhthegreat/vcards-go/internal/cardview"
	"github.com/mrmhthegreat/vcards-go/internal/config"
	"github.com/mrmhthegreat/vcards-go/internal/database"
	vchttp "github.com/mrmhthegreat/vcards-go/internal/http"
	"github.com/mrmhthegreat/vcards-go/internal/payments"
	"github.com/mrmhthegreat/vcards-go/internal/services"
)

func main() {
	cfg := config.Load()

	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	if err := database.Migrate(db); err != nil {
		log.Fatalf("migrate: %v", err)
	}
	if err := database.Seed(db); err != nil {
		log.Fatalf("seed: %v", err)
	}

	renderer, err := vchttp.NewRenderer(cfg)
	if err != nil {
		log.Fatalf("templates: %v", err)
	}

	mailer := services.NewMailer(cfg)
	registry := payments.NewRegistry(cfg)
	payments.RegisterExtraGateways(registry, cfg)

	cardViews, err := cardview.NewRegistry()
	if err != nil {
		log.Fatalf("card templates: %v", err)
	}

	app := &vchttp.App{
		DB:        db,
		Cfg:       cfg,
		Renderer:  renderer,
		Auth:      services.NewAuthService(db),
		Cards:     services.NewVcardService(db),
		Analytics: services.NewAnalyticsService(db),
		Subs:      services.NewSubscriptionService(db),
		Payments:  services.NewPaymentService(db, cfg, registry, mailer),
		Apts:      services.NewAppointmentService(db),
		Mailer:    mailer,
		Registry:  registry,
		CardViews: cardViews,
	}

	engine := vchttp.NewRouter(app)

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      engine,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("%s v%s listening on http://localhost:%s", cfg.AppName, cfg.Version, cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server: %v", err)
		}
	}()

	// graceful shutdown on ctrl-c / SIGTERM
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("shutting down ...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("shutdown: %v", err)
	}
	log.Println("bye")
}
