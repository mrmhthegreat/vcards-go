// Package payments defines the payment gateway abstraction of the platform.
// The original Laravel app supported ten-plus gateways through per-gateway
// controllers; this port reduces them to one interface so additional
// gateways (PayPal, Paystack, Flutterwave, ...) can be added by
// implementing Gateway and registering it in the registry.
package payments

import (
	"fmt"
	"sort"
	"sync"

	"github.com/mrmhthegreat/vcards-go/internal/config"
	"github.com/mrmhthegreat/vcards-go/internal/models"
)

// CheckoutInput carries everything a gateway needs to start a checkout.
type CheckoutInput struct {
	Plan        *models.Plan
	Currency    *models.Currency
	Transaction *models.Transaction
	BaseURL     string // app base url, callbacks are derived from it
	UserEmail   string
	UserName    string
}

// CheckoutResult is what a gateway produces: either a URL to redirect to
// (hosted checkout) or a local page to render (razorpay widget, manual
// instructions, or the built-in sandbox simulator).
type CheckoutResult struct {
	RedirectURL string            // when set, the browser is redirected
	Page        string            // local page key: "razorpay", "manual", "simulated"
	Params      map[string]string // page/render params
}

// Gateway is the contract every payment driver implements.
type Gateway interface {
	Slug() string
	Name() string
	// CreateCheckout starts a payment for the pending transaction.
	CreateCheckout(in CheckoutInput) (CheckoutResult, error)
	// VerifyCallback validates the gateway's success callback and returns
	// an error when the payment cannot be confirmed.
	VerifyCallback(tx *models.Transaction, params map[string]string) error
}

// Registry holds the instantiated gateways.
type Registry struct {
	mu       sync.RWMutex
	gateways map[string]Gateway
	order    []string
	cfg      *config.Config
}

// NewRegistry builds the registry with the built-in gateways.
func NewRegistry(cfg *config.Config) *Registry {
	r := &Registry{gateways: map[string]Gateway{}, cfg: cfg}
	r.Register(&StripeGateway{cfg: cfg})
	r.Register(&RazorpayGateway{cfg: cfg})
	r.Register(&ManualGateway{})
	return r
}

// Register adds a gateway (used for custom drivers too).
func (r *Registry) Register(g Gateway) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.gateways[g.Slug()]; !exists {
		r.order = append(r.order, g.Slug())
	}
	r.gateways[g.Slug()] = g
}

// Get returns a gateway by slug.
func (r *Registry) Get(slug string) (Gateway, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	g, ok := r.gateways[slug]
	if !ok {
		return nil, fmt.Errorf("unknown payment gateway %q", slug)
	}
	return g, nil
}

// Active lists gateways in a stable order.
func (r *Registry) Active() []Gateway {
	r.mu.RLock()
	defer r.mu.RUnlock()
	slugs := append([]string{}, r.order...)
	sort.Strings(slugs)
	out := make([]Gateway, 0, len(slugs))
	for _, s := range slugs {
		out = append(out, r.gateways[s])
	}
	return out
}

// IsSandbox reports whether a gateway is running without real credentials,
// in which case the platform uses its built-in payment simulator.
func IsSandbox(g Gateway, cfg *config.Config) bool {
	switch g.Slug() {
	case "stripe":
		return cfg.StripeSecret == ""
	case "razorpay":
		return cfg.RazorpayKeyID == "" || cfg.RazorpaySecret == ""
	case "paypal":
		return cfg.PaypalClientID == "" || cfg.PaypalSecret == ""
	case "paystack":
		return cfg.PaystackSecretKey == ""
	case "flutterwave":
		return cfg.FlutterwaveSecret == ""
	case "phonepe":
		return cfg.PhonePeMerchantID == "" || cfg.PhonePeSaltKey == ""
	case "sslcommerz":
		return cfg.SSLCommerzStoreID == "" || cfg.SSLCommerzPass == ""
	case "iyzico":
		return cfg.IyzicoApiKey == "" || cfg.IyzicoSecret == ""
	case "mercadopago":
		return cfg.MercadoPagoToken == ""
	case "payfast":
		return cfg.PayfastMerchantID == ""
	default:
		return false
	}
}
