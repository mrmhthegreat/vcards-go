package services

import (
	"bytes"
	"fmt"
	"log"
	"net/smtp"
	"strings"
	"text/template"

	"github.com/mrmhthegreat/vcards-go/internal/config"
)

// Mailer is the mail abstraction (Laravel's mail drivers: "log" and "smtp").
type Mailer interface {
	Send(to, subject, htmlBody string) error
}

// NewMailer picks the driver from config.
func NewMailer(cfg *config.Config) Mailer {
	if cfg.MailDriver == "smtp" && cfg.SMTPHost != "" {
		return &SMTPMailer{cfg: cfg}
	}
	return &LogMailer{}
}

// LogMailer "sends" mail by writing it to the application log — the default
// driver, exactly like MAIL_MAILER=log in a fresh Laravel install.
type LogMailer struct{}

// Send logs the message.
func (m *LogMailer) Send(to, subject, body string) error {
	log.Printf("[mail] to=%s subject=%q\n%s", to, subject, body)
	return nil
}

// SMTPMailer sends real mail over plain/auth SMTP.
type SMTPMailer struct{ cfg *config.Config }

// Send delivers the message.
func (m *SMTPMailer) Send(to, subject, htmlBody string) error {
	cfg := m.cfg
	from := fmt.Sprintf("%s <%s>", cfg.MailFromName, cfg.MailFrom)
	headers := map[string]string{
		"From":         from,
		"To":           to,
		"Subject":      subject,
		"MIME-Version": "1.0",
		"Content-Type": "text/html; charset=UTF-8",
	}
	var msg bytes.Buffer
	for k, v := range headers {
		fmt.Fprintf(&msg, "%s: %s\r\n", k, v)
	}
	msg.WriteString("\r\n" + htmlBody)

	addr := fmt.Sprintf("%s:%d", cfg.SMTPHost, cfg.SMTPPort)
	var auth smtp.Auth
	if cfg.SMTPUser != "" {
		auth = smtp.PlainAuth("", cfg.SMTPUser, cfg.SMTPPass, cfg.SMTPHost)
	}
	return smtp.SendMail(addr, auth, cfg.MailFrom, []string{to}, msg.Bytes())
}

// mailTemplates holds the tiny set of transactional emails (the original
// shipped full EmailTemplates per language — these are the core three).
var mailTemplates = template.Must(template.New("emails").Parse(`
{{define "welcome"}}<!doctype html>
<html><body style="font-family:Arial,Helvetica,sans-serif;background:#f4f5f7;padding:24px">
<div style="max-width:520px;margin:auto;background:#fff;border-radius:12px;overflow:hidden;border:1px solid #e5e7eb">
<div style="background:#6366f1;color:#fff;padding:24px 28px"><h2 style="margin:0;font-size:20px">Welcome to {{.App}}!</h2></div>
<div style="padding:28px;color:#111827;font-size:15px;line-height:1.6">
<p>Hi {{.Name}},</p>
<p>your account is ready. Log in to the dashboard and create your first digital business card — it takes about two minutes.</p>
<p style="margin:28px 0"><a href="{{.URL}}/dashboard" style="background:#6366f1;color:#fff;text-decoration:none;padding:12px 22px;border-radius:8px;display:inline-block">Open my dashboard</a></p>
<p style="color:#6b7280;font-size:13px">If you did not create this account you can safely ignore this email.</p>
</div></div></body></html>{{end}}

{{define "enquiry"}}<!doctype html>
<html><body style="font-family:Arial,Helvetica,sans-serif;background:#f4f5f7;padding:24px">
<div style="max-width:520px;margin:auto;background:#fff;border-radius:12px;overflow:hidden;border:1px solid #e5e7eb">
<div style="background:#111827;color:#fff;padding:24px 28px"><h2 style="margin:0;font-size:20px">New enquiry on {{.CardName}}</h2></div>
<div style="padding:28px;color:#111827;font-size:15px;line-height:1.6">
<p><b>{{.Name}}</b> &lt;{{.Email}}&gt; {{if .Phone}}· {{.Phone}}{{end}}</p>
<p style="background:#f9fafb;border-left:3px solid #6366f1;padding:12px 16px;border-radius:6px">{{.Message}}</p>
</div></div></body></html>{{end}}

{{define "invoice"}}<!doctype html>
<html><body style="font-family:Arial,Helvetica,sans-serif;background:#f4f5f7;padding:24px">
<div style="max-width:520px;margin:auto;background:#fff;border-radius:12px;overflow:hidden;border:1px solid #e5e7eb">
<div style="background:#059669;color:#fff;padding:24px 28px"><h2 style="margin:0;font-size:20px">Payment received</h2></div>
<div style="padding:28px;color:#111827;font-size:15px;line-height:1.6">
<p>Thanks {{.Name}}!</p>
<p>Your subscription to the <b>{{.Plan}}</b> plan is active until <b>{{.Ends}}</b>.</p>
<table style="width:100%;border-collapse:collapse;margin-top:16px">
<tr><td style="padding:8px 0;border-bottom:1px solid #e5e7eb">Transaction</td><td style="padding:8px 0;border-bottom:1px solid #e5e7eb;text-align:right">{{.Txn}}</td></tr>
<tr><td style="padding:8px 0">Amount</td><td style="padding:8px 0;text-align:right"><b>{{.Amount}}</b></td></tr>
</table></div></div></body></html>{{end}}

{{define "reset"}}<!doctype html>
<html><body style="font-family:Arial,Helvetica,sans-serif;background:#f4f5f7;padding:24px">
<div style="max-width:520px;margin:auto;background:#fff;border-radius:12px;overflow:hidden;border:1px solid #e5e7eb">
<div style="background:#e11d48;color:#fff;padding:24px 28px"><h2 style="margin:0;font-size:20px">Reset your password</h2></div>
<div style="padding:28px;color:#111827;font-size:15px;line-height:1.6">
<p>Hi {{.Name}},</p>
<p>we received a request to reset your password. This link is valid for one hour.</p>
<p style="margin:28px 0"><a href="{{.URL}}" style="background:#e11d48;color:#fff;text-decoration:none;padding:12px 22px;border-radius:8px;display:inline-block">Choose a new password</a></p>
<p style="color:#6b7280;font-size:13px">If you did not request this, you can ignore this email.</p>
</div></div></body></html>{{end}}
`))

// SendTemplateEmail renders one of the email templates above and sends it.
func SendTemplateEmail(mailer Mailer, to, subject, templateName string, data map[string]any) {
	var body bytes.Buffer
	if err := mailTemplates.ExecuteTemplate(&body, templateName, data); err != nil {
		log.Printf("[mail] template %s failed: %v", templateName, err)
		return
	}
	if err := mailer.Send(to, subject, body.String()); err != nil {
		log.Printf("[mail] send to %s failed: %v", to, err)
	}
}

// init registers the strings cleaner used by templates.
func init() {
	_ = strings.TrimSpace
}
