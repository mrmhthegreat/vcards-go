// Package services holds the business logic layer — the counterpart of
// Laravel's app/Services + app/Repositories, kept framework-free so it can
// be unit tested with a plain SQLite database.
package services

import (
	"errors"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"github.com/mrmhthegreat/vcards-go/internal/models"
	"github.com/mrmhthegreat/vcards-go/internal/utils"
)

var (
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrEmailTaken         = errors.New("this email is already registered")
	ErrAccountDisabled    = errors.New("your account has been disabled")
	ErrTooManyAttempts    = errors.New("too many login attempts, try again in a few minutes")
	ErrNotFound           = errors.New("record not found")
)

// AuthService handles registration, authentication and profile updates.
type AuthService struct{ DB *gorm.DB }

// NewAuthService constructs the service.
func NewAuthService(db *gorm.DB) *AuthService { return &AuthService{DB: db} }

// Register creates a tenant, a user and a free default subscription — the
// same flow as the original RegisterController.
func (s *AuthService) Register(firstName, lastName, email, password, contact string) (*models.User, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	var count int64
	s.DB.Model(&models.User{}).Where("email = ?", email).Count(&count)
	if count > 0 {
		return nil, ErrEmailTaken
	}

	tenant := models.Tenant{Company: firstName + " " + lastName, Username: utils.Slugify(email)}
	if err := s.DB.Create(&tenant).Error; err != nil {
		return nil, err
	}

	user := &models.User{
		FirstName: firstName, LastName: lastName, Email: email,
		Password: hashPassword(password), Contact: contact,
		Role: models.RoleUser, IsActive: true, Language: "en",
		TenantID: tenant.ID, EmailVerifiedAt: ptr(time.Now()),
	}
	if err := s.DB.Create(user).Error; err != nil {
		return nil, err
	}

	// attach default (free) plan subscription
	var plan models.Plan
	if err := s.DB.Where("is_default = ?", 1).First(&plan).Error; err == nil {
		ends := time.Now().AddDate(100, 0, 0)
		if plan.TrialDays > 0 {
			ends = time.Now().AddDate(0, 0, plan.TrialDays)
		}
		sub := models.Subscription{
			TenantID: tenant.ID, PlanID: plan.ID, PlanAmount: plan.Price,
			PlanFrequency: plan.Frequency, NoOfVCards: plan.NoOfVCards,
			StartsAt: time.Now(), EndsAt: ends, Status: true,
		}
		_ = s.DB.Create(&sub).Error
	}
	return user, nil
}

// Login verifies credentials with a lightweight in-memory rate limiter
// (5 failed attempts per email+IP within 15 minutes).
func (s *AuthService) Login(email, password, ip string) (*models.User, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if !limiter.Allow(email + "|" + ip) {
		return nil, ErrTooManyAttempts
	}
	var user models.User
	if err := s.DB.Where("email = ?", email).First(&user).Error; err != nil {
		limiter.Fail(email + "|" + ip)
		return nil, ErrInvalidCredentials
	}
	if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)) != nil {
		limiter.Fail(email + "|" + ip)
		return nil, ErrInvalidCredentials
	}
	if !user.IsActive {
		return nil, ErrAccountDisabled
	}
	limiter.Reset(email + "|" + ip)
	return &user, nil
}

// UpdateProfile saves name/contact/language changes.
func (s *AuthService) UpdateProfile(user *models.User, firstName, lastName, contact, language string) error {
	user.FirstName = firstName
	user.LastName = lastName
	user.Contact = contact
	if language != "" {
		user.Language = language
	}
	return s.DB.Save(user).Error
}

// ChangePassword validates the current password and stores a new hash.
func (s *AuthService) ChangePassword(user *models.User, current, next string) error {
	if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(current)) != nil {
		return errors.New("current password is incorrect")
	}
	user.Password = hashPassword(next)
	return s.DB.Save(user).Error
}

// FindByEmail looks a user up by email.
func (s *AuthService) FindByEmail(email string) (*models.User, error) {
	var user models.User
	if err := s.DB.Where("email = ?", strings.ToLower(strings.TrimSpace(email))).First(&user).Error; err != nil {
		return nil, ErrNotFound
	}
	return &user, nil
}

// CreatePasswordReset issues a one-hour reset token (password_resets table).
func (s *AuthService) CreatePasswordReset(email string) (string, error) {
	token := utils.RandomString(32)
	pr := models.PasswordReset{Email: strings.ToLower(strings.TrimSpace(email)), Token: token, CreatedAt: time.Now()}
	if err := s.DB.Save(&pr).Error; err != nil {
		return "", err
	}
	return token, nil
}

// ResetPassword applies a password reset when the token is younger than an hour.
func (s *AuthService) ResetPassword(token, password string) error {
	var pr models.PasswordReset
	if err := s.DB.Where("token = ?", token).First(&pr).Error; err != nil {
		return errors.New("invalid or expired reset link")
	}
	if time.Since(pr.CreatedAt) > time.Hour {
		return errors.New("invalid or expired reset link")
	}
	var user models.User
	if err := s.DB.Where("email = ?", pr.Email).First(&user).Error; err != nil {
		return errors.New("invalid or expired reset link")
	}
	user.Password = hashPassword(password)
	if err := s.DB.Save(&user).Error; err != nil {
		return err
	}
	return s.DB.Where("email = ?", pr.Email).Delete(&models.PasswordReset{}).Error
}

func hashPassword(pw string) string {
	b, _ := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.DefaultCost)
	return string(b)
}

func ptr[T any](v T) *T { return &v }

// ---- login rate limiter -------------------------------------------------

type attemptWindow struct {
	count     int
	firstSeen time.Time
}

type rateLimiter struct {
	mu       sync.Mutex
	attempts map[string]*attemptWindow
}

var limiter = &rateLimiter{attempts: map[string]*attemptWindow{}}

const (
	maxAttempts = 5
	windowTTL   = 15 * time.Minute
)

func (r *rateLimiter) Allow(key string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.gc()
	a, ok := r.attempts[key]
	if !ok || time.Since(a.firstSeen) > windowTTL {
		return true
	}
	return a.count < maxAttempts
}

func (r *rateLimiter) Fail(key string) {
	a, ok := r.attempts[key]
	if !ok || time.Since(a.firstSeen) > windowTTL {
		r.attempts[key] = &attemptWindow{count: 1, firstSeen: time.Now()}
		return
	}
	a.count++
}

func (r *rateLimiter) Reset(key string) {
	delete(r.attempts, key)
}

func (r *rateLimiter) gc() {
	for k, a := range r.attempts {
		if time.Since(a.firstSeen) > windowTTL {
			delete(r.attempts, k)
		}
	}
}
