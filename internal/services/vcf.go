package services

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/mrmhthegreat/vcards-go/internal/models"
)

// BuildVCF produces a standard vCard 3.0 (.vcf) file for a card — the port
// of jeroendesloovere/vcard's download in the original EnquiryController /
// public card view. Escaping follows RFC 2426 (backslash, comma, newline).
func BuildVCF(card *models.Vcard, publicURL string) string {
	var b strings.Builder
	b.WriteString("BEGIN:VCARD\r\n")
	b.WriteString("VERSION:3.0\r\n")
	b.WriteString("N:" + escVCF(card.LastName) + ";" + escVCF(card.FirstName) + ";;;\r\n")
	b.WriteString("FN:" + escVCF(displayName(card)) + "\r\n")
	if card.Occupation != "" {
		b.WriteString("TITLE:" + escVCF(card.Occupation) + "\r\n")
	}
	if card.Company != "" {
		b.WriteString("ORG:" + escVCF(card.Company) + "\r\n")
	}
	if card.Email != "" {
		b.WriteString("EMAIL;TYPE=INTERNET:" + escVCF(card.Email) + "\r\n")
	}
	if card.AltEmail != "" {
		b.WriteString("EMAIL;TYPE=INTERNET:" + escVCF(card.AltEmail) + "\r\n")
	}
	if phone := fullPhone(card); phone != "" {
		b.WriteString("TEL;TYPE=CELL:" + escVCF(phone) + "\r\n")
	}
	if card.Location != "" {
		b.WriteString("ADR;TYPE=WORK:;;" + escVCF(card.Location) + ";;;;\r\n")
	}
	if publicURL != "" {
		b.WriteString("URL:" + escVCF(publicURL) + "\r\n")
	}
	if card.DOB != "" {
		b.WriteString("BDAY:" + escVCF(card.DOB) + "\r\n")
	}
	if card.Description != "" {
		b.WriteString("NOTE:" + escVCF(card.Description) + "\r\n")
	}
	b.WriteString("END:VCARD\r\n")
	return b.String()
}

func displayName(card *models.Vcard) string {
	if card.FirstName != "" || card.LastName != "" {
		return strings.TrimSpace(card.FirstName + " " + card.LastName)
	}
	return card.Name
}

// fullPhone combines region code and number like the original card view.
func fullPhone(card *models.Vcard) string {
	p := strings.TrimSpace(card.Phone)
	if p == "" {
		return ""
	}
	if card.RegionCode != "" && !strings.HasPrefix(p, "+") {
		return "+" + strings.TrimPrefix(card.RegionCode, "+") + " " + p
	}
	return p
}

// FullPhone is the exported variant used by templates and handlers.
func FullPhone(card *models.Vcard) string { return fullPhone(card) }

// WhatsAppLink builds a wa.me link from region code + phone.
func WhatsAppLink(card *models.Vcard) string {
	p := fullPhone(card)
	if p == "" {
		return ""
	}
	digits := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, p)
	if digits == "" {
		return ""
	}
	return "https://wa.me/" + digits
}

func escVCF(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, ",", "\\,")
	s = strings.ReplaceAll(s, ";", "\\;")
	s = strings.ReplaceAll(s, "\r\n", "\\n")
	s = strings.ReplaceAll(s, "\n", "\\n")
	return s
}

// SafeQueryURL ensures a link is an absolute http(s) URL or a tel:/mailto:.
func SafeQueryURL(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	switch u.Scheme {
	case "http", "https", "tel", "mailto", "wa":
		return raw
	case "":
		return "https://" + raw
	default:
		return ""
	}
}

// FormatPrice renders an amount with the currency icon, mirroring the
// original's money helper (icon before amount for USD/EUR/GBP/INR).
func FormatPrice(amount float64, icon string) string {
	return fmt.Sprintf("%s%.2f", icon, amount)
}
