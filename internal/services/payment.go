package services

import (
	"encoding/json"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/mrmhthegreat/vcards-go/internal/config"
	"github.com/mrmhthegreat/vcards-go/internal/models"
	"github.com/mrmhthegreat/vcards-go/internal/payments"
)

// PaymentService orchestrates the purchase flow across gateways: it creates
// the pending transaction, asks the gateway for a checkout, verifies
// callbacks and finally activates the subscription.
type PaymentService struct {
	DB       *gorm.DB
	Cfg      *config.Config
	Registry *payments.Registry
	Subs     *SubscriptionService
	Mailer   Mailer
}

// NewPaymentService constructs the service.
func NewPaymentService(db *gorm.DB, cfg *config.Config, registry *payments.Registry, mailer Mailer) *PaymentService {
	return &PaymentService{DB: db, Cfg: cfg, Registry: registry, Subs: NewSubscriptionService(db), Mailer: mailer}
}

// CheckoutResponse tells the handler what to do after starting a purchase.
type CheckoutResponse struct {
	RedirectURL string
	Page        string
	Params      map[string]string
	Transaction *models.Transaction
}

// StartCheckout begins a purchase for the given plan and gateway.
func (s *PaymentService) StartCheckout(user *models.User, plan *models.Plan, gatewaySlug string) (*CheckoutResponse, error) {
	gateway, err := s.Registry.Get(gatewaySlug)
	if err != nil {
		return nil, err
	}
	txType := map[string]int{"stripe": models.TxTypeStripe, "razorpay": models.TxTypeRazorpay, "manual": models.TxTypeManual}[gatewaySlug]
	if txType == 0 {
		txType = models.TxTypeManual
	}

	var currency models.Currency
	s.DB.First(&currency, plan.CurrencyID)

	tx, err := s.Subs.BeginPurchase(user, plan, txType, plan.Price)
	if err != nil {
		return nil, err
	}
	meta, _ := json.Marshal(map[string]any{
		"plan_id": plan.ID, "plan_name": plan.Name,
		"gateway": gatewaySlug, "user_email": user.Email,
	})
	_ = s.Subs.SaveMeta(tx, string(meta))

	res, err := gateway.CreateCheckout(payments.CheckoutInput{
		Plan: plan, Currency: &currency, Transaction: tx,
		BaseURL: s.Cfg.AppURL, UserEmail: user.Email, UserName: user.FullName(),
	})
	if err != nil {
		return nil, err
	}
	return &CheckoutResponse{
		RedirectURL: res.RedirectURL, Page: res.Page, Params: res.Params, Transaction: tx,
	}, nil
}

// CompleteStripe handles the Stripe success callback.
func (s *PaymentService) CompleteStripe(txID, sessionID string) (*models.Subscription, error) {
	return s.complete("stripe", txID, map[string]string{"session_id": sessionID})
}

// CompleteRazorpay handles the Razorpay widget callback.
func (s *PaymentService) CompleteRazorpay(txID string, params map[string]string) (*models.Subscription, error) {
	return s.complete("razorpay", txID, params)
}

// CompleteGateway completes a checkout for any of the extra hosted
// gateways (paypal, paystack, flutterwave, phonepe, sslcommerz, iyzico,
// mercadopago, payfast).
func (s *PaymentService) CompleteGateway(slug, txID string, params map[string]string) (*models.Subscription, error) {
	return s.complete(slug, txID, params)
}

// SimulatedApprove confirms a sandbox payment (used when no real gateway
// credentials are configured — the equivalent of Laravel's local test mode).
func (s *PaymentService) SimulatedApprove(txID string) (*models.Subscription, error) {
	return s.complete("simulated", txID, nil)
}

func (s *PaymentService) complete(slug, txID string, params map[string]string) (*models.Subscription, error) {
	tx, err := s.Subs.PendingTransaction(txID)
	if err != nil {
		return nil, err
	}
	if tx.Status != models.TxStatusPending {
		// already processed — return the existing active subscription
		var sub models.Subscription
		if err := s.DB.Where("transaction_id = ?", tx.TransactionID).First(&sub).Error; err == nil {
			return &sub, nil
		}
		return nil, fmt.Errorf("transaction already processed")
	}
	if slug != "simulated" && slug != "manual" {
		gateway, err := s.Registry.Get(slug)
		if err != nil {
			return nil, err
		}
		if err := gateway.VerifyCallback(tx, params); err != nil {
			return nil, err
		}
	}
	sub, err := s.Subs.ActivateFromTransaction(tx)
	if err != nil {
		return nil, err
	}

	// invoice email
	var plan models.Plan
	var user models.User
	s.DB.First(&plan, sub.PlanID)
	if err := s.DB.Where("tenant_id = ?", tx.TenantID).First(&user).Error; err == nil && user.Email != "" {
		var cur models.Currency
		s.DB.First(&cur, plan.CurrencyID)
		icon := "$"
		if cur.ID != 0 {
			icon = cur.CurrencyIcon
		}
		SendTemplateEmail(s.Mailer, user.Email, "Your "+s.Cfg.AppName+" subscription is active", "invoice", map[string]any{
			"Name": user.FullName(), "Plan": plan.Name, "Ends": sub.EndsAt.Format("Jan 2, 2006"),
			"Txn": tx.TransactionID, "Amount": FormatPrice(tx.Amount, icon),
		})
	}
	return sub, nil
}

// AdminApprove lets a super admin approve a manual/offline transaction.
func (s *PaymentService) AdminApprove(txID string) (*models.Subscription, error) {
	return s.complete("manual", txID, nil)
}

// Cancel marks a pending transaction rejected (user cancelled / failure).
func (s *PaymentService) Cancel(txID string) error {
	tx, err := s.Subs.PendingTransaction(txID)
	if err != nil {
		return err
	}
	if tx.Status != models.TxStatusPending {
		return nil
	}
	return s.Subs.RejectTransaction(tx)
}

// ListTransactions returns the tenant's transactions with plan names joined
// from the meta json (kept simple: separate lookups).
func (s *PaymentService) ListTransactions(tenantID string) []models.Transaction {
	txs := []models.Transaction{}
	s.DB.Where("tenant_id = ?", tenantID).Order("created_at DESC").Limit(50).Find(&txs)
	for i := range txs {
		var m struct {
			PlanName string `json:"plan_name"`
		}
		_ = json.Unmarshal([]byte(txs[i].Meta), &m)
		txs[i].Meta = m.PlanName
	}
	return txs
}

// DaysLeft is a template helper for the subscription page.
func DaysLeft(sub *models.Subscription) int {
	d := int(time.Until(sub.EndsAt).Hours() / 24)
	if d < 0 {
		return 0
	}
	return d
}
