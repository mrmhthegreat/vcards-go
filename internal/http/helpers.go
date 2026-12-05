package http

import (
	"errors"
	"fmt"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/mrmhthegreat/vcards-go/internal/models"
	"github.com/mrmhthegreat/vcards-go/internal/utils"
)

// currentYear for the footer.
func currentYear() int { return time.Now().Year() }

// ClientIP respects the X-Forwarded-For chain set by reverse proxies.
func ClientIP(c *gin.Context) string { return c.ClientIP() }

// allowedImageExts and sniffed content types for upload validation.
var imageMagic = map[string]string{
	"\xff\xd8\xff": "jpg",
	"\x89PNG":      "png",
	"GIF8":         "gif",
}

// saveUpload validates an uploaded image by magic bytes, stores it under
// <uploadDir>/<yyyy>/<mm>/<random>.<ext> and returns the public path
// ("/uploads/..."). The spatie/laravel-medialibrary equivalent.
func saveUpload(c *gin.Context, field, uploadDir string) (string, error) {
	fh, err := c.FormFile(field)
	if err != nil {
		if errors.Is(err, http.ErrMissingFile) {
			return "", nil
		}
		return "", err
	}
	return saveMultipartFile(fh, uploadDir)
}

func saveMultipartFile(fh *multipart.FileHeader, uploadDir string) (string, error) {
	if fh.Size > 8*1024*1024 {
		return "", errors.New("image exceeds the 8 MB limit")
	}
	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(fh.Filename), "."))
	switch ext {
	case "jpg", "jpeg", "png", "gif", "webp", "svg":
	default:
		return "", errors.New("unsupported image type")
	}
	file, err := fh.Open()
	if err != nil {
		return "", err
	}
	defer file.Close()
	head := make([]byte, 512)
	n, _ := file.Read(head)
	if n > 0 && ext != "svg" {
		magic := detectMagic(head[:n])
		if magic == "" {
			return "", errors.New("file is not a valid image")
		}
		if magic == "jpg" && (ext == "jpeg" || ext == "jpg") {
			// fine
		} else if magic != ext && !(magic == "jpg" && ext == "jpeg") {
			return "", errors.New("file content does not match its extension")
		}
		if _, err := file.Seek(0, 0); err != nil {
			return "", err
		}
	}

	now := time.Now()
	dir := filepath.Join(uploadDir, now.Format("2006"), now.Format("01"))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	name := utils.RandomString(8) + "." + ext
	dst, err := os.Create(filepath.Join(dir, name))
	if err != nil {
		return "", err
	}
	defer dst.Close()
	if _, err := file.Seek(0, 0); err != nil {
		return "", err
	}
	if _, err := dst.ReadFrom(file); err != nil {
		return "", err
	}
	return "/uploads/" + now.Format("2006") + "/" + now.Format("01") + "/" + name, nil
}

func detectMagic(b []byte) string {
	for magic, ext := range imageMagic {
		if len(b) >= len(magic) && string(b[:len(magic)]) == magic {
			return ext
		}
	}
	return ""
}

// formUser returns the form value or a fallback when blank.
func formOr(c *gin.Context, key, fallback string) string {
	if v := c.PostForm(key); strings.TrimSpace(v) != "" {
		return v
	}
	return fallback
}

// parseBoolForm interprets checkbox form values.
func parseBoolForm(v string) bool {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "1", "true", "on", "yes":
		return true
	}
	return false
}

// paginate reads ?page= and clamps it to [1..999].
func paginate(c *gin.Context) int {
	p := c.Query("page")
	n := 1
	fmt.Sscanf(p, "%d", &n)
	if n < 1 {
		n = 1
	}
	if n > 999 {
		n = 999
	}
	return n
}

// ownerOfCard fetches a card owned by the logged-in user (admin sees all).
func ownerOfCard(c *gin.Context, app *App, id uint) (*models.Vcard, error) {
	u := CtxUser(c)
	card, err := app.Cards.OwnedBy(u, id)
	if err != nil {
		return nil, err
	}
	return card, nil
}

// redirectBack returns the referring URL or a safe fallback.
func redirectBack(c *gin.Context, fallback string) string {
	ref := c.GetHeader("Referer")
	if ref != "" && strings.HasPrefix(ref, "/") == false {
		// only allow same-host referers
		if strings.Contains(ref, c.Request.Host) {
			return ref
		}
	}
	if strings.HasPrefix(ref, "/") {
		return ref
	}
	return fallback
}
