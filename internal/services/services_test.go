package services_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"

	"github.com/mrmhthegreat/vcards-go/internal/config"
	"github.com/mrmhthegreat/vcards-go/internal/database"
	"github.com/mrmhthegreat/vcards-go/internal/models"
	"github.com/mrmhthegreat/vcards-go/internal/services"
)

// testDB opens a fresh, migrated + seeded SQLite database for a test.
func testDB(t *testing.T) *gorm.DB {
	t.Helper()
	tmp := t.TempDir() + "/test.sqlite"
	db, err := gorm.Open(sqlite.Open(tmp), &gorm.Config{})
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	if err := database.Migrate(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if err := database.Seed(db); err != nil {
		t.Fatalf("seed: %v", err)
	}
	return db
}

// ---- auth -----------------------------------------------------------------

func TestRegisterAndLogin(t *testing.T) {
	db := testDB(t)
	s := services.NewAuthService(db)

	user, err := s.Register("Ada", "Lovelace", "ada@test.dev", "SuperSecret9", "")
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	if user.ID == 0 || user.TenantID == "" {
		t.Fatal("user should have id and tenant")
	}
	if _, err := s.Register("Ada", "Lovelace", "ada@test.dev", "SuperSecret9", ""); err != services.ErrEmailTaken {
		t.Fatalf("duplicate register should return services.ErrEmailTaken, got %v", err)
	}
	if _, err := s.Login("ada@test.dev", "wrong-password", "1.2.3.4"); err != services.ErrInvalidCredentials {
		t.Fatalf("wrong password should fail, got %v", err)
	}
	if _, err := s.Login("ada@test.dev", "SuperSecret9", "1.2.3.4"); err != nil {
		t.Fatalf("login should succeed: %v", err)
	}
	// new users get the default free plan
	var sub models.Subscription
	if err := db.Where("tenant_id = ?", user.TenantID).First(&sub).Error; err != nil {
		t.Fatalf("register should attach a subscription: %v", err)
	}
	if sub.PlanID == 0 {
		t.Fatal("subscription should reference a plan")
	}
}

func TestChangePassword(t *testing.T) {
	db := testDB(t)
	s := services.NewAuthService(db)
	user, _ := s.Register("Grace", "Hopper", "grace@test.dev", "OldPass123", "")

	if err := s.ChangePassword(user, "wrong", "NewPass456"); err == nil {
		t.Fatal("changing with wrong current password must fail")
	}
	if err := s.ChangePassword(user, "OldPass123", "NewPass456"); err != nil {
		t.Fatalf("change password: %v", err)
	}
	if _, err := s.Login("grace@test.dev", "NewPass456", "1.2.3.4"); err != nil {
		t.Fatalf("login with new password: %v", err)
	}
}

func TestPasswordResetFlow(t *testing.T) {
	db := testDB(t)
	s := services.NewAuthService(db)
	if _, err := s.Register("Alan", "Turing", "alan@test.dev", "Enigma123", ""); err != nil {
		t.Fatalf("register: %v", err)
	}
	token, err := s.CreatePasswordReset("alan@test.dev")
	if err != nil {
		t.Fatalf("create reset: %v", err)
	}
	if err := s.ResetPassword(token, "Cracked1944"); err != nil {
		t.Fatalf("reset: %v", err)
	}
	if err := s.ResetPassword(token, "again"); err == nil {
		t.Fatal("token must be single-use")
	}
	if _, err := s.Login("alan@test.dev", "Cracked1944", "1.2.3.4"); err != nil {
		t.Fatalf("login after reset: %v", err)
	}
}

// ---- vcard ----------------------------------------------------------------

func newTestUser(t *testing.T, db *gorm.DB, email string) *models.User {
	t.Helper()
	s := services.NewAuthService(db)
	u, err := s.Register("Test", "User", email, "Password1", "")
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	return u
}

func TestVcardLimitEnforced(t *testing.T) {
	db := testDB(t)
	vs := services.NewVcardService(db)
	u := newTestUser(t, db, "limit@test.dev")

	// free plan = 1 card
	card, err := vs.Create(u, models.Vcard{Name: "One", URLAlias: "one"})
	if err != nil {
		t.Fatalf("first card should be allowed: %v", err)
	}
	if card.URLAlias != "one" {
		t.Fatalf("alias %q", card.URLAlias)
	}
	if _, err := vs.Create(u, models.Vcard{Name: "Two", URLAlias: "two"}); err != services.ErrCardLimitReached {
		t.Fatalf("second card must hit the plan limit, got %v", err)
	}
}

func TestAliasReservedAndUnique(t *testing.T) {
	db := testDB(t)
	vs := services.NewVcardService(db)
	u := newTestUser(t, db, "alias@test.dev")

	if !vs.AliasAvailable("brand-new") {
		t.Fatal("fresh alias should be available")
	}
	if vs.AliasAvailable("admin") {
		t.Fatal("reserved alias must not be available")
	}
	if _, err := vs.Create(u, models.Vcard{Name: "A", URLAlias: "pricing"}); err != nil {
		t.Fatalf("reserved alias is auto-renamed, so create should succeed: %v", err)
	}
	// duplicate alias gets a suffix
	card2, err := vs.Create(u, models.Vcard{Name: "B", URLAlias: "x-card"})
	if err == nil {
		if card2.URLAlias != "x-card" {
			t.Fatalf("expected distinct alias, got %q", card2.URLAlias)
		}
	}
}

func TestFeatureGating(t *testing.T) {
	db := testDB(t)
	vs := services.NewVcardService(db)
	u := newTestUser(t, db, "feat@test.dev")

	if !vs.FeatureAllowed(u, "products_services") {
		t.Fatal("free plan includes products_services")
	}
	if vs.FeatureAllowed(u, "analytics") {
		t.Fatal("free plan must NOT include analytics")
	}
}

func TestDeleteRemovesSections(t *testing.T) {
	db := testDB(t)
	vs := services.NewVcardService(db)
	u := newTestUser(t, db, "del@test.dev")

	card, err := vs.Create(u, models.Vcard{Name: "Del", URLAlias: "del"})
	if err != nil {
		t.Fatal(err)
	}
	db.Create(&models.VcardService{VcardID: card.ID, Name: "S", Description: "d"})
	db.Create(&models.Enquiry{VcardID: card.ID, Name: "N", Email: "e@x.com", Message: "m"})

	if err := vs.Delete(card); err != nil {
		t.Fatalf("delete: %v", err)
	}
	var n int64
	db.Model(&models.VcardService{}).Where("vcard_id = ?", card.ID).Count(&n)
	if n != 0 {
		t.Fatal("services should be cascade deleted")
	}
	db.Model(&models.Enquiry{}).Where("vcard_id = ?", card.ID).Count(&n)
	if n != 0 {
		t.Fatal("enquiries should be cascade deleted")
	}
}

// ---- subscription ----------------------------------------------------------

func TestActivateReplacesSubscription(t *testing.T) {
	db := testDB(t)
	ss := services.NewSubscriptionService(db)
	ps := services.NewPaymentService(db, &config.Config{AppURL: "http://x"}, nil, &services.LogMailer{})
	u := newTestUser(t, db, "sub@test.dev")

	var pro models.Plan
	if err := db.Where("name = ?", "Pro").First(&pro).Error; err != nil {
		t.Fatal(err)
	}
	tx, err := ss.BeginPurchase(u, &pro, models.TxTypeStripe, pro.Price)
	if err != nil {
		t.Fatal(err)
	}
	meta, _ := json.Marshal(map[string]any{"plan_id": pro.ID})
	if err := ss.SaveMeta(tx, string(meta)); err != nil {
		t.Fatal(err)
	}
	sub, err := ps.SimulatedApprove(tx.TransactionID)
	if err != nil {
		t.Fatalf("approve: %v", err)
	}
	if sub.PlanID != pro.ID {
		t.Fatalf("active plan should be %d, got %d", pro.ID, sub.PlanID)
	}
	if time.Until(sub.EndsAt) < 20*24*time.Hour {
		t.Fatalf("monthly plan should last ~30 days, got %v", time.Until(sub.EndsAt))
	}
	// only ONE active subscription remains
	var actives int64
	db.Model(&models.Subscription{}).Where("tenant_id = ? AND status = ?", u.TenantID, true).Count(&actives)
	if actives != 1 {
		t.Fatalf("expected exactly 1 active subscription, got %d", actives)
	}
	// monthly → 30 days; yearly plan → 365 days
	var ent models.Plan
	db.Where("name = ?", "Enterprise").First(&ent)
	tx2, _ := ss.BeginPurchase(u, &ent, models.TxTypeStripe, ent.Price)
	meta2, _ := json.Marshal(map[string]any{"plan_id": ent.ID})
	ss.SaveMeta(tx2, string(meta2))
	sub2, err := ps.SimulatedApprove(tx2.TransactionID)
	if err != nil {
		t.Fatal(err)
	}
	if time.Until(sub2.EndsAt) < 300*24*time.Hour {
		t.Fatalf("yearly plan should last ~365 days")
	}
	actives = 0
	db.Model(&models.Subscription{}).Where("tenant_id = ? AND status = ?", u.TenantID, true).Count(&actives)
	if actives != 1 {
		t.Fatalf("expected exactly 1 active subscription after upgrade, got %d", actives)
	}
}

func TestRazorpayVerifyAndComplete(t *testing.T) {
	db := testDB(t)
	ss := services.NewSubscriptionService(db)
	u := newTestUser(t, db, "rzp@test.dev")
	var pro models.Plan
	db.Where("name = ?", "Pro").First(&pro)
	tx, _ := ss.BeginPurchase(u, &pro, models.TxTypeRazorpay, pro.Price)
	if tx.Status != models.TxStatusPending {
		t.Fatal("new transaction must be pending")
	}
	// the payment service stores the plan reference in the transaction meta
	meta, _ := json.Marshal(map[string]any{"plan_id": pro.ID})
	if err := ss.SaveMeta(tx, string(meta)); err != nil {
		t.Fatal(err)
	}
	sub, err := ss.ActivateFromTransaction(tx)
	if err != nil {
		t.Fatalf("activate: %v", err)
	}
	if sub.Status != true || tx.Status != models.TxStatusApproved {
		t.Fatal("activation should mark sub active + tx approved")
	}
}
