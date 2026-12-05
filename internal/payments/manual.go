package payments

import (
	"fmt"

	"github.com/mrmhthegreat/vcards-go/internal/models"
)

// ManualGateway records an offline payment (bank transfer / cash) that an
// administrator approves in the admin panel — the "payment_type = manual"
// flow of the original.
type ManualGateway struct{}

// Slug identifies the gateway.
func (g *ManualGateway) Slug() string { return "manual" }

// Name is the display name.
func (g *ManualGateway) Name() string { return "Bank transfer / Manual" }

// CreateCheckout always succeeds: the user sees payment instructions and the
// transaction waits in "pending" until the admin approves it.
func (g *ManualGateway) CreateCheckout(in CheckoutInput) (CheckoutResult, error) {
	return CheckoutResult{
		Page:   "manual",
		Params: map[string]string{"txn": in.Transaction.TransactionID},
	}, nil
}

// VerifyCallback never runs for manual payments; approval is manual.
func (g *ManualGateway) VerifyCallback(tx *models.Transaction, params map[string]string) error {
	return fmt.Errorf("manual payments are approved by an administrator")
}
