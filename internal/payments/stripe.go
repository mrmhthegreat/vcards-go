package payments

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/mrmhthegreat/vcards-go/internal/config"
	"github.com/mrmhthegreat/vcards-go/internal/models"
)

// StripeGateway implements Gateway using Stripe's REST API (Checkout
// Sessions). With no secret key configured it falls back to the platform's
// built-in sandbox simulator so the whole flow stays testable offline.
type StripeGateway struct{ cfg *config.Config }

// Slug identifies the gateway.
func (g *StripeGateway) Slug() string { return "stripe" }

// Name is the display name.
func (g *StripeGateway) Name() string { return "Stripe" }

// CreateCheckout opens a hosted Checkout Session for the plan amount.
func (g *StripeGateway) CreateCheckout(in CheckoutInput) (CheckoutResult, error) {
	if g.cfg.StripeSecret == "" {
		return CheckoutResult{
			Page:   "simulated",
			Params: map[string]string{"txn": in.Transaction.TransactionID},
		}, nil
	}

	currency := "usd"
	unit := 100.0
	if in.Currency != nil && in.Currency.CurrencyCode != "" {
		currency = strings.ToLower(in.Currency.CurrencyCode)
	}
	// zero-decimal currencies must not be multiplied (JPY, KRW, ...)
	if currency == "jpy" || currency == "krw" || currency == "vnd" || currency == "clp" {
		unit = 1
	}
	amount := int64(in.Transaction.Amount*unit + 0.5)

	form := url.Values{}
	form.Set("mode", "payment")
	form.Set("client_reference_id", in.Transaction.TransactionID)
	form.Set("customer_email", in.UserEmail)
	form.Set("success_url", fmt.Sprintf("%s/payment/stripe/success?txn=%s&session_id={CHECKOUT_SESSION_ID}", in.BaseURL, in.Transaction.TransactionID))
	form.Set("cancel_url", fmt.Sprintf("%s/payment/cancel?txn=%s", in.BaseURL, in.Transaction.TransactionID))
	form.Set("line_items[0][quantity]", "1")
	form.Set("line_items[0][price_data][currency]", currency)
	form.Set("line_items[0][price_data][unit_amount]", fmt.Sprintf("%d", amount))
	form.Set("line_items[0][price_data][product_data][name]", fmt.Sprintf("%s plan subscription", in.Plan.Name))

	body, err := stripeRequest(g.cfg.StripeSecret, http.MethodPost, "https://api.stripe.com/v1/checkout/sessions", form)
	if err != nil {
		return CheckoutResult{}, fmt.Errorf("stripe checkout failed: %w", err)
	}
	var session struct {
		ID  string `json:"id"`
		URL string `json:"url"`
	}
	if err := json.Unmarshal(body, &session); err != nil {
		return CheckoutResult{}, fmt.Errorf("stripe response decode failed: %w", err)
	}
	if session.URL == "" {
		return CheckoutResult{}, fmt.Errorf("stripe returned no checkout url: %s", string(body))
	}
	return CheckoutResult{RedirectURL: session.URL, Params: map[string]string{"session_id": session.ID}}, nil
}

// VerifyCallback retrieves the session and confirms it was paid.
func (g *StripeGateway) VerifyCallback(tx *models.Transaction, params map[string]string) error {
	sessionID := params["session_id"]
	if sessionID == "" {
		return fmt.Errorf("missing stripe session id")
	}
	if g.cfg.StripeSecret == "" {
		return nil // sandbox mode: simulator already confirmed
	}
	body, err := stripeRequest(g.cfg.StripeSecret, http.MethodGet,
		"https://api.stripe.com/v1/checkout/sessions/"+sessionID, nil)
	if err != nil {
		return fmt.Errorf("stripe session fetch failed: %w", err)
	}
	var session struct {
		PaymentStatus string `json:"payment_status"`
	}
	if err := json.Unmarshal(body, &session); err != nil {
		return err
	}
	if session.PaymentStatus != "paid" {
		return fmt.Errorf("stripe session is not paid (status %q)", session.PaymentStatus)
	}
	return nil
}

// stripeRequest performs a form-encoded call with HTTP basic auth, the
// minimal replacement for the official Stripe SDK.
func stripeRequest(secret, method, endpoint string, form url.Values) ([]byte, error) {
	var reader io.Reader
	if form != nil {
		reader = strings.NewReader(form.Encode())
	}
	req, err := http.NewRequest(method, endpoint, reader)
	if err != nil {
		return nil, err
	}
	req.SetBasicAuth(secret, "")
	if form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	client := &http.Client{Timeout: 20 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("stripe api status %d: %s", resp.StatusCode, string(body))
	}
	return body, nil
}
