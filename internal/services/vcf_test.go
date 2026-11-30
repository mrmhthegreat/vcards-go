package services

import (
	"strings"
	"testing"

	"github.com/mrmhthegreat/vcards-go/internal/models"
)

func TestBuildVCF(t *testing.T) {
	card := &models.Vcard{
		URLAlias: "ada", Name: "Ada Lovelace", FirstName: "Ada", LastName: "Lovelace",
		Occupation: "Mathematician", Company: "Analytical Engines Ltd",
		Email: "ada@example.com", RegionCode: "+44", Phone: "20 1234 5678",
		Location: "London", DOB: "1815-12-10",
		Description: "First programmer, comma lover",
	}
	vcf := BuildVCF(card, "https://x.test/ada")

	for _, want := range []string{
		"BEGIN:VCARD", "VERSION:3.0", "N:Lovelace;Ada;;;", "FN:Ada Lovelace",
		"TITLE:Mathematician", "ORG:Analytical Engines Ltd",
		"TEL;TYPE=CELL:+44 20 1234 5678", "URL:https://x.test/ada",
		"NOTE:First programmer\\, comma lover", "END:VCARD",
	} {
		if !strings.Contains(vcf, want) {
			t.Errorf("VCF missing %q in:\n%s", want, vcf)
		}
	}
	if !strings.HasSuffix(vcf, "END:VCARD\r\n") {
		t.Error("VCF should end with CRLF terminated END:VCARD")
	}
}

func TestWhatsAppLink(t *testing.T) {
	card := &models.Vcard{RegionCode: "+1", Phone: "5550102233"}
	if got := WhatsAppLink(card); got != "https://wa.me/15550102233" {
		t.Fatalf("whatsapp link = %q", got)
	}
	empty := &models.Vcard{}
	if WhatsAppLink(empty) != "" {
		t.Fatal("no phone should yield an empty link")
	}
}

func TestFullPhone(t *testing.T) {
	card := &models.Vcard{RegionCode: "+49", Phone: "30 901820"}
	if got := FullPhone(card); got != "+49 30 901820" {
		t.Fatalf("full phone = %q", got)
	}
	intl := &models.Vcard{Phone: "+1 555"}
	if got := FullPhone(intl); got != "+1 555" {
		t.Fatalf("already-international phone = %q", got)
	}
}

func TestSafeQueryURL(t *testing.T) {
	cases := map[string]string{
		"example.com":         "https://example.com",
		"https://a.b":         "https://a.b",
		"mailto:a@b.c":        "mailto:a@b.c",
		"javascript:alert(1)": "",
		"":                    "",
	}
	for in, want := range cases {
		if got := SafeQueryURL(in); got != want {
			t.Errorf("SafeQueryURL(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestFormatPrice(t *testing.T) {
	if got := FormatPrice(9.5, "$"); got != "$9.50" {
		t.Fatalf("price = %q", got)
	}
}

func TestQRCodePNG(t *testing.T) {
	png, err := QRCodePNG("https://x.test/ada", 200)
	if err != nil {
		t.Fatalf("qr: %v", err)
	}
	if len(png) < 100 {
		t.Fatal("qr png suspiciously small")
	}
	// PNG magic bytes
	if string(png[:4]) != "\x89PNG" {
		t.Fatal("output is not a PNG")
	}
}
