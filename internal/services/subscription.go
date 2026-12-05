package services

import (
	"encoding/json"
	"errors"
	"time"

	"gorm.io/gorm"

	"github.com/mrmhthegreat/vcards-go/internal/models"
	"github.com/mrmhthegreat/vcards-go/internal/utils"
)

// SubscriptionService ports the original subscription workflow: buying a
// plan creates a transaction, a successful payment activates a subscription
// for the plan's period, and the active subscription governs card limits.
type SubscriptionService struct{ DB *gorm.DB }

// NewSubscriptionService constructs the service.
func NewSubscriptionService(db *gorm.DB) *SubscriptionService { return &SubscriptionService{DB: db} }

// Active returns the tenant's active subscription together with its plan.
func (s *SubscriptionService) Active(user *models.User) (*models.Subscription, *models.Plan, error) {
	if user.TenantID == "" {
		return nil, nil, errors.New("user has no tenant")
	}
	var sub models.Subscription
	err := s.DB.Preload("Plan").Preload("Plan.Currency").
		Where("tenant_id = ? AND status = ?", user.TenantID, true).
		Order("ends_at DESC").First(&sub).Error
	if err != nil {
		return nil, nil, err
	}
	if time.Now().After(sub.EndsAt) {
		return nil, nil, errors.New("subscription expired")
	}
	return &sub, sub.Plan, nil
}

// History lists a tenant's subscriptions newest first.
func (s *SubscriptionService) History(tenantID string) []models.Subscription {
	subs := []models.Subscription{}
	s.DB.Preload("Plan").Where("tenant_id = ?", tenantID).Order("created_at DESC").Find(&subs)
	return subs
}

// PendingTransaction fetches a transaction by its public id.
func (s *SubscriptionService) PendingTransaction(txID string) (*models.Transaction, error) {
	var tx models.Transaction
	if err := s.DB.Where("transaction_id = ?", txID).First(&tx).Error; err != nil {
		return nil, ErrNotFound
	}
	return &tx, nil
}

// BeginPurchase creates the pending transaction that a checkout session
// refers back to (mirrors the original PaymentSession flow).
func (s *SubscriptionService) BeginPurchase(user *models.User, plan *models.Plan, gatewayType int, amount float64) (*models.Transaction, error) {
	tx := &models.Transaction{
		TenantID:      user.TenantID,
		TransactionID: "TXN-" + utils.RandomString(10),
		Amount:        amount,
		Type:          gatewayType,
		Status:        models.TxStatusPending,
	}
	if err := s.DB.Create(tx).Error; err != nil {
		return nil, err
	}
	return tx, nil
}

// ActivateFromTransaction marks the transaction approved and activates a
// subscription for the plan period. Called by payment success callbacks and
// by the admin when approving manual payments.
func (s *SubscriptionService) ActivateFromTransaction(tx *models.Transaction) (*models.Subscription, error) {
	var plan models.Plan
	if err := s.DB.Preload("Feature").First(&plan, "id = ?", planIDFromMeta(tx)).Error; err != nil {
		return nil, errors.New("plan no longer exists for this transaction")
	}
	tx.Status = models.TxStatusApproved
	if err := s.DB.Save(tx).Error; err != nil {
		return nil, err
	}

	// one active subscription per tenant — the original's model
	s.DB.Model(&models.Subscription{}).
		Where("tenant_id = ? AND status = ?", tx.TenantID, true).
		Update("status", false)

	now := time.Now()
	months := 1
	if plan.Frequency == models.PlanYearly {
		months = 12
	}
	sub := &models.Subscription{
		TenantID: tx.TenantID, PlanID: plan.ID, TransactionID: tx.TransactionID,
		PlanAmount: tx.Amount, PlanFrequency: plan.Frequency,
		StartsAt: now, EndsAt: now.AddDate(0, months, 0),
		NoOfVCards: plan.NoOfVCards, Status: true, PaymentType: tx.Type,
	}
	if err := s.DB.Create(sub).Error; err != nil {
		return nil, err
	}
	return sub, nil
}

// planIDFromMeta reads the plan id stored in the transaction meta JSON.
func planIDFromMeta(tx *models.Transaction) uint {
	var m struct {
		PlanID uint `json:"plan_id"`
	}
	_ = json.Unmarshal([]byte(tx.Meta), &m)
	return m.PlanID
}

// RejectTransaction marks a transaction rejected (admin or failed payment).
func (s *SubscriptionService) RejectTransaction(tx *models.Transaction) error {
	tx.Status = models.TxStatusRejected
	return s.DB.Save(tx).Error
}

// SaveMeta persists gateway meta onto a transaction.
func (s *SubscriptionService) SaveMeta(tx *models.Transaction, meta string) error {
	tx.Meta = meta
	return s.DB.Save(tx).Error
}
