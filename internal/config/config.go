// Package config loads application configuration from environment
// variables (and an optional .env file), mirroring Laravel's env() usage.
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

// Config holds every runtime setting for the application.
type Config struct {
	AppName    string
	AppURL     string
	AppDebug   bool
	Port       string
	SessionKey string

	DBPath    string
	UploadDir string

	MailDriver   string // "log" or "smtp"
	SMTPHost     string
	SMTPPort     int
	SMTPUser     string
	SMTPPass     string
	MailFrom     string
	MailFromName string

	StripeKey      string
	StripeSecret   string
	RazorpayKeyID  string
	RazorpaySecret string

	// eight extra gateways ported from the original v14 (each activates
	// only when its credentials are set; otherwise the sandbox simulator
	// handles checkout so the flow is always testable).
	PaypalClientID    string
	PaypalSecret      string
	PaypalMode        string // live | sandbox
	PaystackPublicKey string
	PaystackSecretKey string
	FlutterwavePubKey string
	FlutterwaveSecret string
	PhonePeMerchantID string
	PhonePeSaltKey    string
	PhonePeEnv        string // live | sandbox
	SSLCommerzStoreID string
	SSLCommerzPass    string
	SSLCommerzMode    string
	IyzicoApiKey      string
	IyzicoSecret      string
	MercadoPagoToken  string
	PayfastMerchantID string
	PayfastPassphrase string
	PayfastSandbox    bool

	// database driver switch: sqlite (default) | mysql | postgres
	DBDriver string
	DBDSN    string

	Version string
}

// Load reads configuration from the environment. It first tries to load a
// .env file from the working directory (silently ignoring its absence) and
// then falls back to sane defaults for anything missing.
func Load() *Config {
	_ = godotenv.Load()

	cfg := &Config{
		AppName:        env("APP_NAME", "vCards"),
		AppURL:         strings.TrimRight(env("APP_URL", "http://localhost:8080"), "/"),
		AppDebug:       envBool("APP_DEBUG", true),
		Port:           env("PORT", "8080"),
		SessionKey:     env("SESSION_KEY", "change-me-in-production"),
		DBPath:         env("DB_PATH", "storage/vcards.sqlite"),
		UploadDir:      env("UPLOAD_DIR", "storage/uploads"),
		MailDriver:     env("MAIL_DRIVER", "log"),
		SMTPHost:       env("SMTP_HOST", ""),
		SMTPPort:       envInt("SMTP_PORT", 587),
		SMTPUser:       env("SMTP_USER", ""),
		SMTPPass:       env("SMTP_PASS", ""),
		MailFrom:       env("MAIL_FROM", "noreply@vcards.local"),
		MailFromName:   env("MAIL_FROM_NAME", "vCards"),
		StripeKey:      env("STRIPE_KEY", ""),
		StripeSecret:   env("STRIPE_SECRET", ""),
		RazorpayKeyID:  env("RAZORPAY_KEY_ID", ""),
		RazorpaySecret: env("RAZORPAY_SECRET", ""),

		PaypalClientID:    env("PAYPAL_CLIENT_ID", ""),
		PaypalSecret:      env("PAYPAL_SECRET", ""),
		PaypalMode:        env("PAYPAL_MODE", "sandbox"),
		PaystackPublicKey: env("PAYSTACK_PUBLIC_KEY", ""),
		PaystackSecretKey: env("PAYSTACK_SECRET_KEY", ""),
		FlutterwavePubKey: env("FLUTTERWAVE_PUBLIC_KEY", ""),
		FlutterwaveSecret: env("FLUTTERWAVE_SECRET_KEY", ""),
		PhonePeMerchantID: env("PHONEPE_MERCHANT_ID", ""),
		PhonePeSaltKey:    env("PHONEPE_SALT_KEY", ""),
		PhonePeEnv:        env("PHONEPE_ENV", "sandbox"),
		SSLCommerzStoreID: env("SSLCOMMERZ_STORE_ID", ""),
		SSLCommerzPass:    env("SSLCOMMERZ_PASSWORD", ""),
		SSLCommerzMode:    env("SSLCOMMERZ_MODE", "sandbox"),
		IyzicoApiKey:      env("IYZICO_API_KEY", ""),
		IyzicoSecret:      env("IYZICO_SECRET_KEY", ""),
		MercadoPagoToken:  env("MERCADOPAGO_ACCESS_TOKEN", ""),
		PayfastMerchantID: env("PAYFAST_MERCHANT_ID", ""),
		PayfastPassphrase: env("PAYFAST_PASSPHRASE", ""),
		PayfastSandbox:    envBool("PAYFAST_SANDBOX", true),

		DBDriver: env("DB_DRIVER", "sqlite"),
		DBDSN:    env("DB_DSN", ""),

		Version: "1.1.0",
	}

	if cfg.SessionKey == "change-me-in-production" {
		fmt.Println("WARNING: using the default SESSION_KEY. Set SESSION_KEY in your environment or .env file.")
	}
	if err := os.MkdirAll(filepath.Dir(cfg.DBPath), 0o755); err != nil {
		panic(fmt.Sprintf("cannot create database directory: %v", err))
	}
	if err := os.MkdirAll(cfg.UploadDir, 0o755); err != nil {
		panic(fmt.Sprintf("cannot create upload directory: %v", err))
	}
	return cfg
}

func env(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func envBool(key string, fallback bool) bool {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			return b
		}
	}
	return fallback
}

func envInt(key string, fallback int) int {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}
