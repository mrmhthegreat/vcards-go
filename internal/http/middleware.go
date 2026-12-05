package http

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strings"
	"time"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/mrmhthegreat/vcards-go/internal/models"
)

// session helpers -----------------------------------------------------------

func setSession(c *gin.Context, key string, value interface{}) {
	if s := sessionRaw(c); s != nil {
		s.Set(key, value)
		_ = s.Save()
	}
}

// sessionRaw returns the underlying session store.
func sessionRaw(c *gin.Context) sessions.Session {
	return sessions.Default(c)
}

func sessionString(c *gin.Context, key string) string {
	if s := sessions.Default(c); s != nil {
		if v, ok := s.Get(key).(string); ok {
			return v
		}
	}
	return ""
}

func sessionInt(c *gin.Context, key string) int {
	if s := sessions.Default(c); s != nil {
		switch v := s.Get(key).(type) {
		case int:
			return v
		case int64:
			return int(v)
		case uint:
			return int(v)
		case float64:
			return int(v)
		}
	}
	return 0
}

func setFlashSuccess(c *gin.Context, msg string) {
	c.Set("flashSuccess", msg)
	setSession(c, "flash_success", msg)
}
func setFlashError(c *gin.Context, msg string) {
	c.Set("flashError", msg)
	setSession(c, "flash_error", msg)
}

// dbFrom pulls the gorm handle injected by the router.
func dbFrom(c *gin.Context) *gorm.DB {
	if v, ok := c.Get("db"); ok {
		if db, ok := v.(*gorm.DB); ok {
			return db
		}
	}
	return nil
}

func randomHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// auth middleware ------------------------------------------------------------

// CtxUser returns the authenticated user attached by LoadUser (or nil).
func CtxUser(c *gin.Context) *models.User {
	if v, ok := c.Get("currentUser"); ok {
		if u, ok := v.(*models.User); ok && u != nil && u.ID != 0 {
			return u
		}
	}
	return nil
}

// LoadUser hydrates the current user from the session on every request and
// prepares the CSRF token + interface language.
func LoadUser() gin.HandlerFunc {
	return func(c *gin.Context) {
		if uid := sessionInt(c, "user_id"); uid != 0 {
			var user models.User
			if err := dbFrom(c).First(&user, uid).Error; err == nil && user.IsActive {
				c.Set("currentUser", &user)
				if user.Language != "" {
					c.Set("lang", user.Language)
				}
			}
		}
		// flash notices (set by previous request)
		if m := sessionString(c, "flash_success"); m != "" {
			c.Set("flashSuccess", m)
			sessions.Default(c).Delete("flash_success")
			_ = sessions.Default(c).Save()
		}
		if m := sessionString(c, "flash_error"); m != "" {
			c.Set("flashError", m)
			sessions.Default(c).Delete("flash_error")
			_ = sessions.Default(c).Save()
		}
		// language override cookie (front-site switch)
		if lang, err := c.Cookie("lang"); err == nil && lang != "" {
			c.Set("lang", lang)
		}
		// csrf token
		csrf := sessionString(c, "csrf_token")
		if csrf == "" {
			csrf = randomHex(16)
			setSession(c, "csrf_token", csrf)
		}
		c.Set("csrf", csrf)
		c.Next()
	}
}

// RequireAuth redirects guests to the login page (Laravel "auth" middleware).
func RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		if CtxUser(c) == nil {
			setFlashError(c, "Please log in to continue.")
			c.Redirect(http.StatusFound, "/login")
			c.Abort()
			return
		}
		c.Next()
	}
}

// RequireAdmin guards the admin area (Laravel role:super_admin middleware).
func RequireAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		u := CtxUser(c)
		if u == nil {
			setFlashError(c, "Please log in to continue.")
			c.Redirect(http.StatusFound, "/login")
			c.Abort()
			return
		}
		if !u.IsSuperAdmin() {
			c.Redirect(http.StatusFound, "/dashboard")
			c.Abort()
			return
		}
		c.Next()
	}
}

// CSRF rejects web POST requests whose _token field does not match the
// session token (Laravel's VerifyCsrfToken).
func CSRF() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Method != http.MethodPost {
			c.Next()
			return
		}
		if strings.HasPrefix(c.Request.URL.Path, "/api/") {
			c.Next()
			return
		}
		token := c.PostForm("_token")
		if token == "" {
			token = c.GetHeader("X-CSRF-Token")
		}
		if token == "" || token != sessionString(c, "csrf_token") {
			c.String(http.StatusForbidden, "CSRF token mismatch.")
			c.Abort()
			return
		}
		c.Next()
	}
}

// APIToken authenticates /api requests with a Sanctum-style bearer token:
// only the SHA-256 hash is stored, the raw token is shown once at creation.
func APIToken() gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, JSONError{Message: "missing bearer token"})
			return
		}
		raw := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
		sum := sha256.Sum256([]byte(raw))
		hash := hex.EncodeToString(sum[:])

		var token models.PersonalAccessToken
		if err := dbFrom(c).Where("token = ?", hash).First(&token).Error; err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, JSONError{Message: "invalid or revoked token"})
			return
		}
		if token.ExpiresAt != nil && time.Now().After(*token.ExpiresAt) {
			c.AbortWithStatusJSON(http.StatusUnauthorized, JSONError{Message: "token expired"})
			return
		}
		var user models.User
		if err := dbFrom(c).First(&user, token.TokenableID).Error; err != nil || !user.IsActive {
			c.AbortWithStatusJSON(http.StatusUnauthorized, JSONError{Message: "token user not found"})
			return
		}
		now := time.Now()
		dbFrom(c).Model(&token).Update("last_used_at", now)
		c.Set("currentUser", &user)
		c.Next()
	}
}

// RequireAdminAPI guards admin-scoped API endpoints.
func RequireAdminAPI() gin.HandlerFunc {
	return func(c *gin.Context) {
		u := CtxUser(c)
		if u == nil || !u.IsSuperAdmin() {
			c.AbortWithStatusJSON(http.StatusForbidden, JSONError{Message: "super admin access required"})
			return
		}
		c.Next()
	}
}
