package services

import (
	"bytes"

	qrcode "github.com/skip2/go-qrcode"
)

// QRCodePNG renders a QR code pointing at url and returns PNG bytes — the Go
// equivalent of the bacon/bacon-qr-code + simplesoftwareio/simple-qrcode duo
// used by the original Laravel project.
func QRCodePNG(url string, size int) ([]byte, error) {
	if size <= 0 {
		size = 300
	}
	var buf bytes.Buffer
	qr, err := qrcode.New(url, qrcode.Medium)
	if err != nil {
		return nil, err
	}
	if err := qr.Write(size, &buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
