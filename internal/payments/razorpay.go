package payments

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/mrmhthegreat/vcards-go/internal/config"
	"github.com/mrmhthegreat/vcards-go/internal/models"
)

// RazorpayGateway implements Gateway against the Razorpay Orders API with
// classic checkout. Signature verification follows Razorpay's documented
// HMAC-SHA256(order_id|payment_id, key_secret) scheme.
type RazorpayGateway struct{ cfg *config.Config }

// Slug identifies the gateway.
func (g *RazorpayGateway) Slug() string { return "razorpay" }

// Name is the display name.
func (g *RazorpayGateway) Name() string { return "Razorpay" }

// CreateCheckout creates a Razorpay order; the caller then renders the
// checkout page that opens the Razorpay widget with the returned order id.
func (g *RazorpayGateway) CreateCheckout(in CheckoutInput) (CheckoutResult, error) {
	if g.cfg.RazorpayKeyID == "" || g.cfg.RazorpaySecret == "" {
		return CheckoutResult{
			Page:   "simulated",
			Params: map[string]string{"txn": in.Transaction.TransactionID},
		}, nil
	}

	currency := "USD"
	if in.Currency != nil && in.Currency.CurrencyCode != "" {
		currency = strings.ToUpper(in.Currency.CurrencyCode)
	}
	// razorpay expects the smallest currency unit (paise/cents)
	amount := int64(in.Transaction.Amount*100 + 0.5)

	payload, _ := json.Marshal(map[string]any{
		"amount":   amount,
		"currency": currency,
		"receipt":  in.Transaction.TransactionID,
		"notes":    map[string]string{"txn": in.Transaction.TransactionID, "plan": in.Plan.Name},
	})
	req, err := http.NewRequest(http.MethodPost, "https://api.razorpay.com/v1/orders", bytes.NewReader(payload))
	if err != nil {
		return CheckoutResult{}, err
	}
	req.SetBasicAuth(g.cfg.RazorpayKeyID, g.cfg.RazorpaySecret)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 20 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return CheckoutResult{}, fmt.Errorf("razorpay order failed: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode >= 300 {
		return CheckoutResult{}, fmt.Errorf("razorpay api status %d: %s", resp.StatusCode, string(body))
	}
	var order struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(body, &order); err != nil {
		return CheckoutResult{}, err
	}
	if order.ID == "" {
		return CheckoutResult{}, fmt.Errorf("razorpay returned no order id")
	}
	return CheckoutResult{
		Page: "razorpay",
		Params: map[string]string{
			"order_id": order.ID, "txn": in.Transaction.TransactionID,
			"key_id": g.cfg.RazorpayKeyID,
			"name":   in.UserName, "email": in.UserEmail,
			"amount": fmt.Sprintf("%d", amount), "currency": currency,
		},
	}, nil
}

// VerifyCallback checks the HMAC signature posted by the Razorpay widget.
func (g *RazorpayGateway) VerifyCallback(tx *models.Transaction, params map[string]string) error {
	orderID := params["razorpay_order_id"]
	paymentID := params["razorpay_payment_id"]
	signature := params["razorpay_signature"]
	if orderID == "" || paymentID == "" || signature == "" {
		return fmt.Errorf("missing razorpay callback parameters")
	}
	if g.cfg.RazorpaySecret == "" {
		return nil // sandbox simulator
	}
	if !VerifyRazorpaySignature(orderID, paymentID, signature, g.cfg.RazorpaySecret) {
		return fmt.Errorf("razorpay signature verification failed")
	}
	return nil
}

// VerifyRazorpaySignature computes HMAC-SHA256("order_id|payment_id", secret)
// and compares it with the provided signature (constant time).
func VerifyRazorpaySignature(orderID, paymentID, signature, secret string) bool {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(orderID + "|" + paymentID))
	expected := hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(expected), []byte(signature))
}
