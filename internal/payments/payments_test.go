package payments

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/url"
	"strings"
	"testing"

	"github.com/mrmhthegreat/vcards-go/internal/config"
	"github.com/mrmhthegreat/vcards-go/internal/models"
)

func TestVerifyRazorpaySignature(t *testing.T) {
	secret := "test_secret"
	orderID := "order_ABC123"
	paymentID := "pay_XYZ789"

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(orderID + "|" + paymentID))
	good := hex.EncodeToString(mac.Sum(nil))

	if !VerifyRazorpaySignature(orderID, paymentID, good, secret) {
		t.Fatal("valid signature should verify")
	}
	if VerifyRazorpaySignature(orderID, paymentID, good, "wrong_secret") {
		t.Fatal("signature with wrong secret must fail")
	}
	if VerifyRazorpaySignature(orderID, "pay_TAMPERED", good, secret) {
		t.Fatal("tampered payment id must fail")
	}
	if VerifyRazorpaySignature(orderID, paymentID, "deadbeef", secret) {
		t.Fatal("garbage signature must fail")
	}
}

func TestRegistry(t *testing.T) {
	r := NewRegistry(nil)
	for _, slug := range []string{"stripe", "razorpay", "manual"} {
		g, err := r.Get(slug)
		if err != nil {
			t.Fatalf("gateway %s: %v", slug, err)
		}
		if g.Slug() != slug {
			t.Fatalf("slug mismatch: %s != %s", g.Slug(), slug)
		}
	}
	if _, err := r.Get("nope"); err == nil {
		t.Fatal("unknown gateway should error")
	}
	if len(r.Active()) != 3 {
		t.Fatalf("expected 3 gateways, got %d", len(r.Active()))
	}
}

func TestManualGatewayCheckout(t *testing.T) {
	g := &ManualGateway{}
	res, err := g.CreateCheckout(CheckoutInput{Transaction: &models.Transaction{TransactionID: "TXN-TEST"}})
	if err != nil {
		t.Fatal(err)
	}
	if res.Page != "manual" {
		t.Fatalf("manual gateway should render the manual page, got %q", res.Page)
	}
}

func TestExtraGatewaysSandboxFallback(t *testing.T) {
	cfg := &config.Config{}
	r := NewRegistry(cfg)
	RegisterExtraGateways(r, cfg)

	want := []string{"stripe", "razorpay", "manual",
		"paypal", "paystack", "flutterwave", "phonepe",
		"sslcommerz", "iyzico", "mercadopago", "payfast"}
	if len(r.Active()) != len(want) {
		t.Fatalf("expected %d gateways, got %d", len(want), len(r.Active()))
	}
	tx := &models.Transaction{TransactionID: "TXN-X", Amount: 25}
	for _, slug := range want[3:] {
		g, err := r.Get(slug)
		if err != nil {
			t.Fatalf("gateway %s: %v", slug, err)
		}
		if !IsSandbox(g, cfg) {
			t.Fatalf("gateway %s should be sandbox without keys", slug)
		}
		res, err := g.CreateCheckout(CheckoutInput{Transaction: tx, BaseURL: "http://localhost:8080"})
		if err != nil {
			t.Fatalf("%s checkout: %v", slug, err)
		}
		if res.Page != "simulated" {
			t.Fatalf("%s should fall back to the simulator, got %+v", slug, res)
		}
	}
}

func TestPayfastSignatureAndVerify(t *testing.T) {
	cfg := &config.Config{PayfastMerchantID: "10000100", PayfastPassphrase: "s3cr3t", PayfastSandbox: true}
	r := NewRegistry(cfg)
	RegisterExtraGateways(r, cfg)
	g, err := r.Get("payfast")
	if err != nil {
		t.Fatal(err)
	}
	if IsSandbox(g, cfg) {
		t.Fatal("payfast with merchant id should not be sandbox")
	}
	tx := &models.Transaction{TransactionID: "PF-TXN-1", Amount: 10}
	res, err := g.CreateCheckout(CheckoutInput{Transaction: tx, BaseURL: "http://localhost:8080", UserEmail: "a@b.c", UserName: "A B"})
	if err != nil {
		t.Fatal(err)
	}
	if res.RedirectURL == "" || !strings.Contains(res.RedirectURL, "sandbox.payfast.co.za") {
		t.Fatalf("payfast should build a hosted URL, got %+v", res)
	}
	// verify with a matching signature built from the same params
	q := url.Values{}
	q.Set("m_payment_id", "PF-TXN-1")
	q.Set("payment_status", "COMPLETE")
	q.Set("amount", "10.00")
	sig := payfastSignature(q, cfg.PayfastPassphrase)
	params := map[string]string{"m_payment_id": "PF-TXN-1", "payment_status": "COMPLETE", "amount": "10.00", "signature": sig}
	if err := g.VerifyCallback(tx, params); err != nil {
		t.Fatalf("payfast verify should pass: %v", err)
	}
	// tampered signature fails
	params["signature"] = "deadbeef"
	if err := g.VerifyCallback(tx, params); err == nil {
		t.Fatal("tampered payfast signature should fail")
	}
}

func TestFlutterwaveHashVerify(t *testing.T) {
	cfg := &config.Config{FlutterwavePubKey: "FLWPUBK-test", FlutterwaveSecret: "FLWSECK-test"}
	r := NewRegistry(cfg)
	RegisterExtraGateways(r, cfg)
	g, _ := r.Get("flutterwave")
	tx := &models.Transaction{TransactionID: "FLW-1", Amount: 9}
	mac := hmac.New(sha256.New, []byte(cfg.FlutterwaveSecret))
	mac.Write([]byte("FLW-1"))
	hash := hex.EncodeToString(mac.Sum(nil))
	err := g.VerifyCallback(tx, map[string]string{
		"status": "successful", "tx_ref": "FLW-1", "vericon_hash": hash,
	})
	if err != nil {
		t.Fatalf("flutterwave verify should pass: %v", err)
	}
	err = g.VerifyCallback(tx, map[string]string{
		"status": "successful", "tx_ref": "FLW-1", "vericon_hash": "bad",
	})
	if err == nil {
		t.Fatal("bad flutterwave hash should fail")
	}
}
