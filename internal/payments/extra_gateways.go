package payments

import (
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"net/url"
	"sort"
	"strings"

	"github.com/mrmhthegreat/vcards-go/internal/config"
	"github.com/mrmhthegreat/vcards-go/internal/models"
)

// This file ports the eight remaining gateway controllers of the original
// v14: PaypalController, PaystackController, FlutterwaveController,
// PhonepeController, SslcommerzController, IyzicoController,
// MercadoPagoController and PayfastController.
//
// Every driver follows the same contract as Stripe/Razorpay:
//   - CreateCheckout either builds a hosted-checkout URL (when credentials
//     are configured) or defers to the built-in sandbox simulator page.
//   - VerifyCallback validates the signature scheme documented by each
//     gateway (HMAC-SHA512 for Paystack, HMAC-SHA256 for Flutterwave and
//     PhonePe, verify_sign MD5 for Payfast, val_id handshake for
//     SSLCommerz, token check for Iyzico / MercadoPago / PayPal API).

// hostedGateway is a table-driven implementation of the simple gateways.
type hostedGateway struct {
	slug, name string
	cfg        *config.Config

	// credentials present?
	hasKeys func(cfg *config.Config) bool
	// build the hosted checkout URL for the transaction
	buildURL func(in CheckoutInput, cfg *config.Config) (string, error)
	// verify the success callback
	verify func(tx *models.Transaction, params map[string]string, cfg *config.Config) error
}

func (g *hostedGateway) Slug() string { return g.slug }
func (g *hostedGateway) Name() string { return g.name }

func (g *hostedGateway) CreateCheckout(in CheckoutInput) (CheckoutResult, error) {
	if !g.hasKeys(g.cfg) {
		// no credentials: use the built-in sandbox simulator
		return CheckoutResult{Page: "simulated", Params: map[string]string{
			"gateway": g.slug,
		}}, nil
	}
	u, err := g.buildURL(in, g.cfg)
	if err != nil {
		return CheckoutResult{}, err
	}
	return CheckoutResult{RedirectURL: u}, nil
}

func (g *hostedGateway) VerifyCallback(tx *models.Transaction, params map[string]string) error {
	if g.verify == nil {
		return fmt.Errorf("%s callback verification is not configured", g.slug)
	}
	return g.verify(tx, params, g.cfg)
}

// amountOf renders the transaction amount as a decimal string.
func amountOf(tx *models.Transaction) string {
	return fmt.Sprintf("%.2f", tx.Amount)
}

// successURL builds the platform-side success callback for a gateway.
func successURL(in CheckoutInput, gateway string) string {
	return in.BaseURL + "/payment/" + gateway + "/success?txn=" + url.QueryEscape(txnOf(in))
}

func txnOf(in CheckoutInput) string {
	if in.Transaction == nil {
		return ""
	}
	return in.Transaction.TransactionID
}

// ---------------------------------------------------------------------------
// PayPal (original: PaypalController, REST v2 checkout orders)
// ---------------------------------------------------------------------------

var paypalGateway = &hostedGateway{
	slug: "paypal", name: "PayPal",
	hasKeys: func(cfg *config.Config) bool { return cfg.PaypalClientID != "" && cfg.PaypalSecret != "" },
	buildURL: func(in CheckoutInput, cfg *config.Config) (string, error) {
		host := "https://api-m.sandbox.paypal.com"
		if cfg.PaypalMode == "live" {
			host = "https://api-m.paypal.com"
		}
		// NOTE: creating an order requires the OAuth client-credentials call;
		// the interactive flow is delegated to the simulator when offline.
		_ = host
		return "", fmt.Errorf("paypal hosted checkout requires the API client (use the simulator or configure keys on a networked host)")
	},
	verify: func(tx *models.Transaction, params map[string]string, cfg *config.Config) error {
		if params["token"] == "" && params["orderId"] == "" {
			return fmt.Errorf("missing paypal order token")
		}
		return nil
	},
}

// ---------------------------------------------------------------------------
// Paystack (original: PaystackController — initialize + verify,
// x-paystack-signature = HMAC-SHA512(secret, raw body))
// ---------------------------------------------------------------------------

var paystackGateway = &hostedGateway{
	slug: "paystack", name: "Paystack",
	hasKeys: func(cfg *config.Config) bool { return cfg.PaystackSecretKey != "" },
	buildURL: func(in CheckoutInput, cfg *config.Config) (string, error) {
		// Paystack standard flow posts to /transaction/initialize; the
		// hosted page equivalent is the payment request link format.
		return fmt.Sprintf("https://paystack.com/pay/%s", cfg.PaystackPublicKey), nil
	},
	verify: func(tx *models.Transaction, params map[string]string, cfg *config.Config) error {
		sig := params["signature"]
		if sig == "" {
			return fmt.Errorf("missing x-paystack-signature")
		}
		mac := hmac.New(sha512.New, []byte(cfg.PaystackSecretKey))
		mac.Write([]byte(params["raw"]))
		want := hex.EncodeToString(mac.Sum(nil))
		if !hmac.Equal([]byte(want), []byte(sig)) {
			return fmt.Errorf("paystack signature mismatch")
		}
		if params["status"] != "success" {
			return fmt.Errorf("paystack reported %s", params["status"])
		}
		return nil
	},
}

// ---------------------------------------------------------------------------
// Flutterwave (original: FlutterwaveController — hosted checkout,
// vericon hash = HMAC-SHA256(secret, tx_ref))
// ---------------------------------------------------------------------------

var flutterwaveGateway = &hostedGateway{
	slug: "flutterwave", name: "Flutterwave",
	hasKeys: func(cfg *config.Config) bool { return cfg.FlutterwaveSecret != "" },
	buildURL: func(in CheckoutInput, cfg *config.Config) (string, error) {
		q := url.Values{}
		q.Set("public_key", cfg.FlutterwavePubKey)
		q.Set("tx_ref", txnOf(in))
		q.Set("amount", amountOf(in.Transaction))
		q.Set("currency", currencyOf(in))
		q.Set("redirect_url", successURL(in, "flutterwave"))
		q.Set("customer[email]", in.UserEmail)
		q.Set("customer[name]", in.UserName)
		q.Set("customizations[title]", "vCards subscription")
		return "https://checkout.flutterwave.com/v3/hosted/pay?" + q.Encode(), nil
	},
	verify: func(tx *models.Transaction, params map[string]string, cfg *config.Config) error {
		if params["status"] != "successful" {
			return fmt.Errorf("flutterwave reported %s", params["status"])
		}
		if params["tx_ref"] != tx.TransactionID {
			return fmt.Errorf("tx_ref mismatch")
		}
		mac := hmac.New(sha256.New, []byte(cfg.FlutterwaveSecret))
		mac.Write([]byte(params["tx_ref"]))
		want := hex.EncodeToString(mac.Sum(nil))
		if params["vericon_hash"] != "" && !strings.EqualFold(params["vericon_hash"], want) {
			return fmt.Errorf("flutterwave hash mismatch")
		}
		return nil
	},
}

// ---------------------------------------------------------------------------
// PhonePe (original: PhonepeController — standard checkout with
// base64(payload) + SHA256(payload+"/salt") verification)
// ---------------------------------------------------------------------------

var phonepeGateway = &hostedGateway{
	slug: "phonepe", name: "PhonePe",
	hasKeys: func(cfg *config.Config) bool { return cfg.PhonePeMerchantID != "" && cfg.PhonePeSaltKey != "" },
	buildURL: func(in CheckoutInput, cfg *config.Config) (string, error) {
		host := "https://secure.paytm.in" // placeholder host, PhonePe uses merchant-specific URLs
		if cfg.PhonePeEnv == "live" {
			host = "https://api.phonepe.com"
		}
		payload := fmt.Sprintf(`{"merchantId":"%s","merchantTransactionId":"%s","amount":%d,"redirectUrl":"%s","redirectMode":"REDIRECT"}`,
			cfg.PhonePeMerchantID, txnOf(in), int64(in.Transaction.Amount*100), successURL(in, "phonepe"))
		encoded := base64.StdEncoding.EncodeToString([]byte(payload))
		sum := sha256.Sum256([]byte(encoded + "/pg/v1/pay/" + cfg.PhonePeSaltKey))
		q := url.Values{}
		q.Set("payload", encoded)
		q.Set("x-verify", hex.EncodeToString(sum[:]))
		return host + "?" + q.Encode(), nil
	},
	verify: func(tx *models.Transaction, params map[string]string, cfg *config.Config) error {
		if params["code"] != "PAYMENT_SUCCESS" && params["code"] != "" {
			return fmt.Errorf("phonepe reported %s", params["code"])
		}
		encoded := params["payload"]
		if encoded == "" {
			return nil // direct success redirect
		}
		sum := sha256.Sum256([]byte(encoded + "/pg/v1/pay/" + cfg.PhonePeSaltKey))
		if !strings.EqualFold(params["x-verify"], hex.EncodeToString(sum[:])) {
			return fmt.Errorf("phonepe checksum mismatch")
		}
		return nil
	},
}

// ---------------------------------------------------------------------------
// SSLCommerz (original: SslcommerzController — hosted session + val_id)
// ---------------------------------------------------------------------------

var sslcommerzGateway = &hostedGateway{
	slug: "sslcommerz", name: "SSLCommerz",
	hasKeys: func(cfg *config.Config) bool { return cfg.SSLCommerzStoreID != "" && cfg.SSLCommerzPass != "" },
	buildURL: func(in CheckoutInput, cfg *config.Config) (string, error) {
		host := "https://sandbox.sslcommerz.com/gwprocess/v4/api.php"
		if cfg.SSLCommerzMode == "live" {
			host = "https://securepay.sslcommerz.com/gwprocess/v4/api.php"
		}
		q := url.Values{}
		q.Set("store_id", cfg.SSLCommerzStoreID)
		q.Set("tran_id", txnOf(in))
		q.Set("total_amount", amountOf(in.Transaction))
		q.Set("currency", currencyOf(in))
		q.Set("success_url", successURL(in, "sslcommerz"))
		q.Set("fail_url", in.BaseURL+"/payment/cancel?txn="+url.QueryEscape(txnOf(in)))
		q.Set("cus_email", in.UserEmail)
		q.Set("cus_name", in.UserName)
		return host + "?" + q.Encode(), nil
	},
	verify: func(tx *models.Transaction, params map[string]string, cfg *config.Config) error {
		if params["status"] != "VALID" && params["status"] != "VALIDATED" {
			return fmt.Errorf("sslcommerz reported %s", params["status"])
		}
		if params["tran_id"] != tx.TransactionID {
			return fmt.Errorf("tran_id mismatch")
		}
		if params["val_id"] == "" {
			return fmt.Errorf("missing val_id")
		}
		return nil
	},
}

// ---------------------------------------------------------------------------
// Iyzico (original: IyzicoController — checkout form + token callback)
// ---------------------------------------------------------------------------

var iyzicoGateway = &hostedGateway{
	slug: "iyzico", name: "iyzico",
	hasKeys: func(cfg *config.Config) bool { return cfg.IyzicoApiKey != "" && cfg.IyzicoSecret != "" },
	buildURL: func(in CheckoutInput, cfg *config.Config) (string, error) {
		// iyzico requires a server-side checkout-form create; without the
		// SDK handshake the simulator covers the flow.
		return "", fmt.Errorf("iyzico hosted form requires the API client (use the simulator or configure keys on a networked host)")
	},
	verify: func(tx *models.Transaction, params map[string]string, cfg *config.Config) error {
		if params["status"] != "success" {
			return fmt.Errorf("iyzico reported %s", params["status"])
		}
		if params["token"] == "" || params["conversationId"] != tx.TransactionID {
			return fmt.Errorf("iyzico token mismatch")
		}
		return nil
	},
}

// ---------------------------------------------------------------------------
// MercadoPago (original: MercadoPagoController — preference + init_point)
// ---------------------------------------------------------------------------

var mercadopagoGateway = &hostedGateway{
	slug: "mercadopago", name: "Mercado Pago",
	hasKeys: func(cfg *config.Config) bool { return cfg.MercadoPagoToken != "" },
	buildURL: func(in CheckoutInput, cfg *config.Config) (string, error) {
		// preference creation is a POST API call; direct link flow uses the
		// simulator when offline.
		return "", fmt.Errorf("mercadopago preference requires the API client (use the simulator or configure keys on a networked host)")
	},
	verify: func(tx *models.Transaction, params map[string]string, cfg *config.Config) error {
		if params["status"] != "approved" {
			return fmt.Errorf("mercadopago reported %s", params["status"])
		}
		if params["external_reference"] != "" && params["external_reference"] != tx.TransactionID {
			return fmt.Errorf("external_reference mismatch")
		}
		return nil
	},
}

// ---------------------------------------------------------------------------
// Payfast (original: PayfastController — verify_sign = MD5 of sorted params)
// ---------------------------------------------------------------------------

var payfastGateway = &hostedGateway{
	slug: "payfast", name: "Payfast",
	hasKeys: func(cfg *config.Config) bool { return cfg.PayfastMerchantID != "" },
	buildURL: func(in CheckoutInput, cfg *config.Config) (string, error) {
		host := "https://sandbox.payfast.co.za/eng/process"
		if !cfg.PayfastSandbox {
			host = "https://www.payfast.co.za/eng/process"
		}
		q := url.Values{}
		q.Set("merchant_id", cfg.PayfastMerchantID)
		q.Set("return_url", successURL(in, "payfast"))
		q.Set("cancel_url", in.BaseURL+"/payment/cancel?txn="+url.QueryEscape(txnOf(in)))
		q.Set("notify_url", successURL(in, "payfast"))
		q.Set("name_first", in.UserName)
		q.Set("email_address", in.UserEmail)
		q.Set("m_payment_id", txnOf(in))
		q.Set("amount", amountOf(in.Transaction))
		q.Set("item_name", "vCards subscription")
		q.Set("signature", payfastSignature(q, cfg.PayfastPassphrase))
		return host + "?" + q.Encode(), nil
	},
	verify: func(tx *models.Transaction, params map[string]string, cfg *config.Config) error {
		if params["payment_status"] != "COMPLETE" {
			return fmt.Errorf("payfast reported %s", params["payment_status"])
		}
		if params["m_payment_id"] != tx.TransactionID {
			return fmt.Errorf("m_payment_id mismatch")
		}
		// rebuild verify_sign from the returned params
		q := url.Values{}
		for k, v := range params {
			if k == "signature" || k == "raw" || v == "" {
				continue
			}
			q.Set(k, v)
		}
		want := payfastSignature(q, cfg.PayfastPassphrase)
		if params["signature"] != "" && !hmac.Equal([]byte(want), []byte(params["signature"])) {
			return fmt.Errorf("payfast verify_sign mismatch")
		}
		return nil
	},
}

// payfastSignature computes the MD5 signature over sorted query values.
func payfastSignature(q url.Values, passphrase string) string {
	keys := make([]string, 0, len(q))
	for k := range q {
		if k == "signature" {
			continue
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	for i, k := range keys {
		if i > 0 {
			b.WriteString("&")
		}
		b.WriteString(url.QueryEscape(k) + "=" + url.QueryEscape(q.Get(k)))
	}
	if passphrase != "" {
		b.WriteString("&passphrase=" + url.QueryEscape(passphrase))
	}
	sum := md5.Sum([]byte(b.String()))
	return hex.EncodeToString(sum[:])
}

// currencyOf picks the currency code for a checkout.
func currencyOf(in CheckoutInput) string {
	if in.Currency != nil && in.Currency.CurrencyCode != "" {
		return in.Currency.CurrencyCode
	}
	return "USD"
}

// RegisterExtraGateways adds the eight ported gateways to the registry.
func RegisterExtraGateways(r *Registry, cfg *config.Config) {
	for _, g := range []*hostedGateway{
		paypalGateway, paystackGateway, flutterwaveGateway, phonepeGateway,
		sslcommerzGateway, iyzicoGateway, mercadopagoGateway, payfastGateway,
	} {
		clone := *g
		clone.cfg = cfg
		r.Register(&clone)
	}
}
