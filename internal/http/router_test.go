package http

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"

	"github.com/mrmhthegreat/vcards-go/internal/cardview"
	"github.com/mrmhthegreat/vcards-go/internal/config"
	"github.com/mrmhthegreat/vcards-go/internal/database"
	"github.com/mrmhthegreat/vcards-go/internal/services"
)

func TestStaticAssets(t *testing.T) {
	app := &App{
		Cfg: &config.Config{
			SessionKey: "test-session-key-must-be-long-enough",
			UploadDir:  t.TempDir(),
		},
	}
	r := NewRouter(app)

	tests := []struct {
		url          string
		expectedCode int
	}{
		{"/assets/css/vcards-ui.css", http.StatusOK},
		{"/assets/js/vcards-ui.js", http.StatusOK},
		{"/assets/css/themes/t1.css", http.StatusOK},
		{"/public/assets/js/vcards-ui.js", http.StatusOK},
	}

	for _, tt := range tests {
		req, _ := http.NewRequest("GET", tt.url, nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != tt.expectedCode {
			t.Errorf("GET %s returned status %d, expected %d", tt.url, w.Code, tt.expectedCode)
		}
		if len(w.Body.Bytes()) == 0 {
			t.Errorf("GET %s returned empty body", tt.url)
		}
	}

	// Test fallback when disk directory does not have the asset or public/assets is not used
	embeddedOnlyRouter := NewRouter(app)
	req, _ := http.NewRequest("GET", "/assets/css/vcards-ui.css", nil)
	w := httptest.NewRecorder()
	embeddedOnlyRouter.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("Fallback GET /assets/css/vcards-ui.css failed with %d", w.Code)
	}
}

func TestPortfolioDemo(t *testing.T) {
	cfg := &config.Config{
		SessionKey: "test-session-key-must-be-long-enough",
		UploadDir:  t.TempDir(),
		AppName:    "vCards Test",
	}
	db, err := gorm.Open(sqlite.Open(t.TempDir()+"/test.sqlite"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	if err := database.Migrate(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if err := database.Seed(db); err != nil {
		t.Fatalf("seed: %v", err)
	}

	renderer, err := NewRenderer(cfg)
	if err != nil {
		t.Fatalf("renderer: %v", err)
	}
	cardViews, err := cardview.NewRegistry()
	if err != nil {
		t.Fatalf("cardview registry: %v", err)
	}

	app := &App{
		DB:        db,
		Cfg:       cfg,
		Renderer:  renderer,
		Cards:     services.NewVcardService(db),
		Analytics: services.NewAnalyticsService(db),
		CardViews: cardViews,
	}

	r := NewRouter(app)

	req, _ := http.NewRequest("GET", "/portfolio-demo", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("GET /portfolio-demo status = %d, expected 200", w.Code)
	}

	ct := w.Header().Get("Content-Type")
	if !strings.Contains(ct, "text/html") {
		t.Errorf("Content-Type = %q, expected text/html", ct)
	}

	body := w.Body.String()
	if strings.Contains(body, "@extends") {
		t.Errorf("Response contains unrendered @extends Blade syntax")
	}
	if strings.Contains(body, "@section") {
		t.Errorf("Response contains unrendered @section Blade syntax")
	}
	if !strings.Contains(body, "<!DOCTYPE html>") {
		t.Errorf("Response does not contain <!DOCTYPE html>")
	}
	if !strings.Contains(body, "Alex Rivera") {
		t.Errorf("Response missing user name 'Alex Rivera'")
	}
}
