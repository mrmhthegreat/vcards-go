package http

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/mrmhthegreat/vcards-go/internal/models"
	"github.com/mrmhthegreat/vcards-go/internal/services"
)

// ManageSubscription renders the subscription page: active plan, history
// and transactions (original /manage-subscription).
func (app *App) ManageSubscription(c *gin.Context) {
	u := CtxUser(c)
	sub, plan, err := app.Subs.Active(u)
	history := app.Subs.History(u.TenantID)
	transactions := app.Payments.ListTransactions(u.TenantID)
	var plans []models.Plan
	app.DB.Preload("Currency").Preload("Feature").Where("is_active = ?", true).Order("price").Find(&plans)

	data := map[string]any{
		"Plans": plans, "History": history, "Transactions": transactions,
		"Gateways": app.Registry.Active(),
		"Sandbox": map[string]bool{
			"stripe":   app.Cfg.StripeSecret == "",
			"razorpay": app.Cfg.RazorpayKeyID == "" || app.Cfg.RazorpaySecret == "",
		},
	}
	if err == nil {
		data["Subscription"] = sub
		data["Plan"] = plan
		data["DaysLeft"] = services.DaysLeft(sub)
	}
	app.Renderer.Render(c, http.StatusOK, "dashboard/subscription", data)
}

// CheckoutStart begins a purchase with the chosen gateway
// (original buySubscription / checkout routes).
func (app *App) CheckoutStart(c *gin.Context) {
	u := CtxUser(c)
	var plan models.Plan
	if err := app.DB.Preload("Feature").First(&plan, paramID(c, "planID")).Error; err != nil {
		app.Static404(c)
		return
	}
	if !plan.IsActive {
		setFlashError(c, "That plan is not available.")
		c.Redirect(http.StatusFound, "/pricing")
		return
	}
	if plan.Price <= 0 {
		// free plan: attach directly
		sub := &models.Subscription{
			TenantID: u.TenantID, PlanID: plan.ID, PlanAmount: 0,
			PlanFrequency: plan.Frequency, StartsAt: nowUTC(),
			EndsAt: nowUTC().AddDate(100, 0, 0), NoOfVCards: plan.NoOfVCards, Status: true,
		}
		app.DB.Create(sub)
		setFlashSuccess(c, "You are now on the "+plan.Name+" plan.")
		c.Redirect(http.StatusFound, "/dashboard/subscription")
		return
	}

	gatewaySlug := c.DefaultQuery("gateway", "stripe")
	res, err := app.Payments.StartCheckout(u, &plan, gatewaySlug)
	if err != nil {
		setFlashError(c, err.Error())
		c.Redirect(http.StatusFound, "/dashboard/subscription")
		return
	}
	switch {
	case res.RedirectURL != "":
		c.Redirect(http.StatusFound, res.RedirectURL)
	case res.Page == "razorpay":
		app.Renderer.Render(c, http.StatusOK, "payments/razorpay", map[string]any{
			"Title": "Complete your payment", "Params": res.Params, "Plan": plan, "Txn": res.Transaction,
		})
	case res.Page == "manual":
		app.Renderer.Render(c, http.StatusOK, "payments/manual", map[string]any{
			"Title": "Bank transfer instructions", "Txn": res.Transaction, "Plan": plan,
		})
	default:
		app.Renderer.Render(c, http.StatusOK, "payments/simulated", map[string]any{
			"Title": "Sandbox payment", "Txn": res.Transaction, "Plan": plan,
		})
	}
}

// StripeSuccess completes a Stripe checkout.
func (app *App) StripeSuccess(c *gin.Context) {
	txn := c.Query("txn")
	sessionID := c.Query("session_id")
	sub, err := app.Payments.CompleteStripe(txn, sessionID)
	if err != nil {
		setFlashError(c, "Payment could not be verified: "+err.Error())
		c.Redirect(http.StatusFound, "/dashboard/subscription")
		return
	}
	app.afterPaymentSuccess(sub)
	setFlashSuccess(c, "Payment received — subscription active until "+sub.EndsAt.Format("Jan 2, 2006")+".")
	c.Redirect(http.StatusFound, "/dashboard/subscription")
}

// RazorpayVerify handles the widget callback.
func (app *App) RazorpayVerify(c *gin.Context) {
	txn := c.PostForm("txn")
	params := map[string]string{
		"razorpay_payment_id": c.PostForm("razorpay_payment_id"),
		"razorpay_order_id":   c.PostForm("razorpay_order_id"),
		"razorpay_signature":  c.PostForm("razorpay_signature"),
	}
	sub, err := app.Payments.CompleteRazorpay(txn, params)
	if err != nil {
		setFlashError(c, "Payment could not be verified: "+err.Error())
		c.Redirect(http.StatusFound, "/dashboard/subscription")
		return
	}
	app.afterPaymentSuccess(sub)
	setFlashSuccess(c, "Payment received — subscription active until "+sub.EndsAt.Format("Jan 2, 2006")+".")
	c.Redirect(http.StatusFound, "/dashboard/subscription")
}

// PaymentCancel rejects a pending transaction.
func (app *App) PaymentCancel(c *gin.Context) {
	if err := app.Payments.Cancel(c.Query("txn")); err != nil {
		setFlashError(c, "Could not cancel the payment.")
	} else {
		setFlashSuccess(c, "Payment cancelled — no charge was made.")
	}
	c.Redirect(http.StatusFound, "/dashboard/subscription")
}

// SimulatedPage shows the built-in sandbox payment screen.
func (app *App) SimulatedPage(c *gin.Context) {
	tx, err := app.Subs.PendingTransaction(c.Param("txn"))
	if err != nil {
		app.Static404(c)
		return
	}
	var plan models.Plan
	app.DB.First(&plan, planIDOf(tx))
	app.Renderer.Render(c, http.StatusOK, "payments/simulated", map[string]any{
		"Title": "Sandbox payment", "Txn": tx, "Plan": plan,
	})
}

// SimulatedApprove confirms a sandbox payment.
func (app *App) SimulatedApprove(c *gin.Context) {
	sub, err := app.Payments.SimulatedApprove(c.Param("txn"))
	if err != nil {
		setFlashError(c, err.Error())
		c.Redirect(http.StatusFound, "/dashboard/subscription")
		return
	}
	app.afterPaymentSuccess(sub)
	setFlashSuccess(c, "Sandbox payment approved — subscription active until "+sub.EndsAt.Format("Jan 2, 2006")+".")
	c.Redirect(http.StatusFound, "/dashboard/subscription")
}

// SimulatedCancel rejects a sandbox payment.
func (app *App) SimulatedCancel(c *gin.Context) {
	_ = app.Payments.Cancel(c.Param("txn"))
	setFlashSuccess(c, "Sandbox payment cancelled.")
	c.Redirect(http.StatusFound, "/dashboard/subscription")
}

// planIDOf extracts the plan from transaction meta (small local helper).
func planIDOf(tx *models.Transaction) uint {
	var m struct {
		PlanID uint `json:"plan_id"`
	}
	_ = jsonUnmarshalString(tx.Meta, &m)
	return m.PlanID
}

// afterPaymentSuccess runs post-payment side effects: affiliate commission
// credit for referred users (original: subscription payment hooks).
func (app *App) afterPaymentSuccess(sub *models.Subscription) {
	if sub == nil {
		return
	}
	var u models.User
	if app.DB.Where("tenant_id = ?", sub.TenantID).First(&u).Error != nil {
		return
	}
	app.CreditAffiliateCommission(&u, sub.PlanAmount)
}

// GatewaySuccess completes a checkout for any of the eight extra hosted
// gateways (original: per-gateway success callbacks).
func (app *App) GatewaySuccess(c *gin.Context) {
	slug := c.Param("gateway")
	txn := c.Query("txn")
	if txn == "" {
		txn = c.Query("tran_id")
	}
	if txn == "" {
		txn = c.Query("m_payment_id")
	}
	if txn == "" {
		txn = c.Query("merchantTransactionId")
	}
	if txn == "" {
		setFlashError(c, "Missing transaction reference.")
		c.Redirect(http.StatusFound, "/dashboard/subscription")
		return
	}
	params := map[string]string{}
	for _, k := range []string{
		"session_id", "token", "orderId", "status", "code", "val_id", "tran_id",
		"tx_ref", "vericon_hash", "signature", "payment_status", "m_payment_id",
		"external_reference", "payload", "x-verify", "conversationId",
	} {
		if v := c.Query(k); v != "" {
			params[k] = v
		}
	}
	sub, err := app.Payments.CompleteGateway(slug, txn, params)
	if err != nil {
		setFlashError(c, "Payment could not be verified: "+err.Error())
		c.Redirect(http.StatusFound, "/dashboard/subscription")
		return
	}
	app.afterPaymentSuccess(sub)
	setFlashSuccess(c, "Payment received — subscription active until "+sub.EndsAt.Format("Jan 2, 2006")+".")
	c.Redirect(http.StatusFound, "/dashboard/subscription")
}
