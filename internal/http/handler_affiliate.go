package http

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/mrmhthegreat/vcards-go/internal/models"
)

// ---------------------------------------------------------------------------
// Affiliate service helpers (original AffiliationController)
// ---------------------------------------------------------------------------

// randomAffiliateCode generates an 8-char referral code.
func randomAffiliateCode() string {
	b := make([]byte, 4)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// EnsureAffiliateCode returns the user's referral code, creating one lazily.
func (app *App) EnsureAffiliateCode(u *models.User) string {
	if u.AffiliateCode == "" {
		code := randomAffiliateCode()
		for {
			var dupe int64
			app.DB.Model(&models.User{}).Where("affiliate_code = ?", code).Count(&dupe)
			if dupe == 0 {
				break
			}
			code = randomAffiliateCode()
		}
		app.DB.Model(u).Update("affiliate_code", code)
		u.AffiliateCode = code
	}
	return u.AffiliateCode
}

// AffiliateStats aggregates the ledger for a user.
type AffiliateStats struct {
	TotalEarned  float64
	Balance      float64
	Withdrawn    float64
	Pending      float64
	Referred     int64
	ReferredName []models.User
}

// affiliateStatsFor computes earnings minus approved withdrawals.
func (app *App) affiliateStatsFor(u *models.User) AffiliateStats {
	var s AffiliateStats
	var rows []models.AffiliateUser
	app.DB.Where("affiliated_by = ?", u.ID).Find(&rows)
	for _, r := range rows {
		s.TotalEarned += r.Amount
	}
	var referrals []models.User
	app.DB.Where("referred_by = ?", u.ID).Find(&referrals)
	s.Referred = int64(len(referrals))
	s.ReferredName = referrals

	var wds []models.Withdrawal
	app.DB.Where("user_id = ?", u.ID).Find(&wds)
	for _, w := range wds {
		switch w.IsApproved {
		case models.WithdrawApproved:
			s.Withdrawn += w.Amount
		case models.WithdrawPending:
			s.Pending += w.Amount
		}
	}
	s.Balance = s.TotalEarned - s.Withdrawn - s.Pending
	return s
}

// affiliateSettings reads the global config (original settings keys).
func (app *App) affiliateSettings() (enabled bool, amount float64, kind string) {
	var s models.Setting
	enabled = false
	amount = 10
	kind = models.AffiliatePercent
	if app.DB.First(&s, "key = ?", "enable_affiliation").Error == nil {
		enabled = s.Value == "1" || strings.EqualFold(s.Value, "true")
	}
	if app.DB.First(&s, "key = ?", "affiliation_amount").Error == nil {
		if v, err := strconv.ParseFloat(s.Value, 64); err == nil {
			amount = v
		}
	}
	if app.DB.First(&s, "key = ?", "affiliation_amount_type").Error == nil && s.Value != "" {
		kind = s.Value
	}
	return
}

// CreditAffiliateCommission is called after a successful subscription
// payment to credit the referrer (original: SubscriptionController hooks).
func (app *App) CreditAffiliateCommission(u *models.User, paidAmount float64) {
	if u == nil || u.ReferredBy == 0 {
		return
	}
	enabled, amount, kind := app.affiliateSettings()
	if !enabled {
		return
	}
	commission := amount
	if kind == models.AffiliatePercent {
		commission = paidAmount * amount / 100
	}
	if commission <= 0 {
		return
	}
	// credit once per referred user, like the original ledger
	var exists int64
	app.DB.Model(&models.AffiliateUser{}).Where("affiliated_by = ? AND user_id = ?", u.ReferredBy, u.ID).Count(&exists)
	if exists > 0 {
		return
	}
	app.DB.Create(&models.AffiliateUser{
		AffiliatedBy: u.ReferredBy, UserID: u.ID, Amount: commission,
	})
}

// ---------------------------------------------------------------------------
// Dashboard (original: /dashboard/affiliation + withdrawals)
// ---------------------------------------------------------------------------

// AffiliateOverview shows earnings, referrals and the withdrawal form.
func (app *App) AffiliateOverview(c *gin.Context) {
	u := CtxUser(c)
	enabled, amount, kind := app.affiliateSettings()
	code := ""
	if enabled {
		code = app.EnsureAffiliateCode(u)
	}
	stats := app.affiliateStatsFor(u)
	var ledger []models.AffiliateUser
	app.DB.Preload("Referred").Where("affiliated_by = ?", u.ID).Order("id DESC").Find(&ledger)
	var wds []models.Withdrawal
	app.DB.Where("user_id = ?", u.ID).Order("id DESC").Find(&wds)
	app.Renderer.Render(c, http.StatusOK, "dashboard/affiliate", payloadMap{
		"Enabled": enabled, "Code": code, "Amount": amount, "Kind": kind,
		"Stats": stats, "Ledger": ledger, "Withdrawals": wds,
		"ShareURL":    app.Cfg.AppURL + "/register?ref=" + code,
		"MinWithdraw": 10.0,
	})
}

// AffiliateWithdraw files a payout request.
func (app *App) AffiliateWithdraw(c *gin.Context) {
	u := CtxUser(c)
	enabled, _, _ := app.affiliateSettings()
	if !enabled {
		setFlashError(c, "The affiliate program is not active.")
		c.Redirect(http.StatusFound, "/dashboard/affiliate")
		return
	}
	amount, _ := strconv.ParseFloat(c.PostForm("amount"), 64)
	stats := app.affiliateStatsFor(u)
	if amount < 10 {
		setFlashError(c, "Minimum withdrawal is 10.00.")
	} else if amount > stats.Balance {
		setFlashError(c, "Amount exceeds your withdrawable balance.")
	} else {
		app.DB.Create(&models.Withdrawal{
			UserID: u.ID, Email: u.Email, Amount: amount, IsApproved: models.WithdrawPending,
		})
		setFlashSuccess(c, "Withdrawal requested — an admin will review it shortly.")
	}
	c.Redirect(http.StatusFound, "/dashboard/affiliate")
}

// ---------------------------------------------------------------------------
// Ref attribution (original: ?ref=code cookie)
// ---------------------------------------------------------------------------

// AffiliateRefMiddleware captures ?ref=CODE into a 30-day cookie.
func AffiliateRefMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if code := c.Query("ref"); code != "" {
			c.SetCookie("vcards_ref", code, 60*60*24*30, "/", "", false, false)
		}
		c.Next()
	}
}

// ResolveReferrer looks up the referrer from the cookie at registration.
func (app *App) ResolveReferrer(c *gin.Context) uint {
	code, err := c.Cookie("vcards_ref")
	if err != nil || code == "" {
		return 0
	}
	var referrer models.User
	if app.DB.Where("affiliate_code = ?", code).First(&referrer).Error != nil {
		return 0
	}
	return referrer.ID
}

// ---------------------------------------------------------------------------
// Admin (original: super admin affiliation settings + withdrawals)
// ---------------------------------------------------------------------------

// AdminAffiliates lists payouts pending approval + program stats.
func (app *App) AdminAffiliates(c *gin.Context) {
	var wds []models.Withdrawal
	app.DB.Order("CASE is_approved WHEN 0 THEN 0 ELSE 1 END, id DESC").Find(&wds)
	var users []models.User
	app.DB.Where("affiliate_code != ''").Find(&users)
	type row struct {
		User  models.User
		Stats AffiliateStats
	}
	rows := make([]row, 0, len(users))
	for _, u := range users {
		rows = append(rows, row{User: u, Stats: app.affiliateStatsFor(&u)})
	}
	_, amount, kind := app.affiliateSettings()
	app.Renderer.Render(c, http.StatusOK, "admin/affiliates", payloadMap{
		"Withdrawals": wds, "Rows": rows, "Amount": amount, "Kind": kind,
	})
}

// AdminWithdrawApprove marks a payout approved.
func (app *App) AdminWithdrawApprove(c *gin.Context) {
	var wd models.Withdrawal
	if err := app.DB.First(&wd, paramID(c, "id")).Error; err != nil {
		app.Static404(c)
		return
	}
	if wd.IsApproved == models.WithdrawPending {
		wd.IsApproved = models.WithdrawApproved
		wd.UpdatedAt = time.Now()
		app.DB.Save(&wd)
		var u models.User
		if app.DB.First(&u, wd.UserID).Error == nil {
			go app.Mailer.Send(u.Email, "Withdrawal approved",
				fmt.Sprintf("Hi %s,\n\nYour withdrawal of %.2f has been approved and is on its way.", u.FirstName, wd.Amount))
		}
	}
	setFlashSuccess(c, "Withdrawal approved.")
	c.Redirect(http.StatusFound, "/admin/affiliates")
}

// AdminWithdrawReject rejects a payout with a note.
func (app *App) AdminWithdrawReject(c *gin.Context) {
	var wd models.Withdrawal
	if err := app.DB.First(&wd, paramID(c, "id")).Error; err != nil {
		app.Static404(c)
		return
	}
	if wd.IsApproved == models.WithdrawPending {
		wd.IsApproved = models.WithdrawRejected
		wd.RejectionNote = strings.TrimSpace(c.PostForm("note"))
		if wd.RejectionNote == "" {
			wd.RejectionNote = "Request could not be processed."
		}
		app.DB.Save(&wd)
	}
	setFlashSuccess(c, "Withdrawal rejected.")
	c.Redirect(http.StatusFound, "/admin/affiliates")
}
