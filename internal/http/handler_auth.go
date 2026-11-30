package http

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/mrmhthegreat/vcards-go/internal/services"
)

// ShowLogin renders the login form.
func (app *App) ShowLogin(c *gin.Context) {
	if CtxUser(c) != nil {
		c.Redirect(http.StatusFound, "/dashboard")
		return
	}
	app.Renderer.Render(c, http.StatusOK, "auth/login", nil)
}

// Login authenticates the user and starts the session.
func (app *App) Login(c *gin.Context) {
	email := strings.TrimSpace(c.PostForm("email"))
	password := c.PostForm("password")
	user, err := app.Auth.Login(email, password, ClientIP(c))
	if err != nil {
		setFlashError(c, err.Error())
		c.Redirect(http.StatusFound, "/login")
		return
	}
	setSession(c, "user_id", int(user.ID))
	setFlashSuccess(c, "Welcome back, "+user.FirstName+"!")
	dest := "/dashboard"
	if user.IsSuperAdmin() {
		dest = "/admin"
	}
	if next := c.Query("next"); strings.HasPrefix(next, "/") && !strings.HasPrefix(next, "//") {
		dest = next
	}
	c.Redirect(http.StatusFound, dest)
}

// ShowRegister renders the signup form.
func (app *App) ShowRegister(c *gin.Context) {
	if CtxUser(c) != nil {
		c.Redirect(http.StatusFound, "/dashboard")
		return
	}
	app.Renderer.Render(c, http.StatusOK, "auth/register", nil)
}

// Register creates the account (tenant + user + free subscription) and
// sends the welcome email.
func (app *App) Register(c *gin.Context) {
	first := strings.TrimSpace(c.PostForm("first_name"))
	last := strings.TrimSpace(c.PostForm("last_name"))
	email := strings.TrimSpace(c.PostForm("email"))
	password := c.PostForm("password")
	confirm := c.PostForm("password_confirmation")
	contact := strings.TrimSpace(c.PostForm("contact"))

	if first == "" || last == "" || email == "" || len(password) < 8 {
		setFlashError(c, "All fields are required and the password must be at least 8 characters.")
		c.Redirect(http.StatusFound, "/register")
		return
	}
	if password != confirm {
		setFlashError(c, "Passwords do not match.")
		c.Redirect(http.StatusFound, "/register")
		return
	}

	user, err := app.Auth.Register(first, last, email, password, contact)
	if err != nil {
		setFlashError(c, err.Error())
		c.Redirect(http.StatusFound, "/register")
		return
	}
	// affiliate attribution: remember the referrer from the ?ref cookie
	if refID := app.ResolveReferrer(c); refID != 0 && refID != user.ID {
		app.DB.Model(user).Update("referred_by", refID)
	}
	services.SendTemplateEmail(app.Mailer, user.Email, "Welcome to "+app.Cfg.AppName, "welcome", map[string]any{
		"Name": user.FullName(), "App": app.Cfg.AppName, "URL": app.Cfg.AppURL,
	})
	setSession(c, "user_id", int(user.ID))
	setFlashSuccess(c, "Account created — welcome aboard!")
	c.Redirect(http.StatusFound, "/dashboard")
}

// Logout destroys the session.
func (app *App) Logout(c *gin.Context) {
	_ = clearSession(c)
	c.Redirect(http.StatusFound, "/")
}

// ShowForgot renders the reset request form.
func (app *App) ShowForgot(c *gin.Context) {
	app.Renderer.Render(c, http.StatusOK, "auth/forgot", nil)
}

// SendResetLink emails a one-hour reset link (logged by the log mailer).
func (app *App) SendResetLink(c *gin.Context) {
	email := strings.TrimSpace(c.PostForm("email"))
	user, err := app.Auth.FindByEmail(email)
	if err != nil {
		// do not disclose whether the account exists
		setFlashSuccess(c, "If that email exists, a reset link has been sent.")
		c.Redirect(http.StatusFound, "/login")
		return
	}
	token, err := app.Auth.CreatePasswordReset(user.Email)
	if err != nil {
		setFlashError(c, "Could not create the reset link, please try again.")
		c.Redirect(http.StatusFound, "/forgot-password")
		return
	}
	services.SendTemplateEmail(app.Mailer, user.Email, "Reset your password", "reset", map[string]any{
		"Name": user.FullName(), "URL": app.Cfg.AppURL + "/reset-password/" + token,
	})
	setFlashSuccess(c, "If that email exists, a reset link has been sent.")
	c.Redirect(http.StatusFound, "/login")
}

// ShowReset renders the new-password form.
func (app *App) ShowReset(c *gin.Context) {
	app.Renderer.Render(c, http.StatusOK, "auth/reset", map[string]any{"Token": c.Param("token")})
}

// DoReset applies the new password.
func (app *App) DoReset(c *gin.Context) {
	token := c.PostForm("token")
	password := c.PostForm("password")
	confirm := c.PostForm("password_confirmation")
	if len(password) < 8 || password != confirm {
		setFlashError(c, "Passwords must match and be at least 8 characters.")
		c.Redirect(http.StatusFound, "/reset-password/"+token)
		return
	}
	if err := app.Auth.ResetPassword(token, password); err != nil {
		setFlashError(c, err.Error())
		c.Redirect(http.StatusFound, "/forgot-password")
		return
	}
	setFlashSuccess(c, "Password updated — you can log in now.")
	c.Redirect(http.StatusFound, "/login")
}

// ShowProfile renders the profile page.
func (app *App) ShowProfile(c *gin.Context) {
	app.Renderer.Render(c, http.StatusOK, "dashboard/profile", nil)
}

// UpdateProfile saves profile changes.
func (app *App) UpdateProfile(c *gin.Context) {
	u := CtxUser(c)
	if err := app.Auth.UpdateProfile(u,
		strings.TrimSpace(c.PostForm("first_name")),
		strings.TrimSpace(c.PostForm("last_name")),
		strings.TrimSpace(c.PostForm("contact")),
		strings.TrimSpace(c.PostForm("language")),
	); err != nil {
		setFlashError(c, "Could not save your profile.")
	} else {
		setFlashSuccess(c, "Profile updated.")
	}
	c.Redirect(http.StatusFound, "/dashboard/profile")
}

// ChangePassword updates the password after checking the current one.
func (app *App) ChangePassword(c *gin.Context) {
	u := CtxUser(c)
	err := app.Auth.ChangePassword(u, c.PostForm("current_password"), c.PostForm("password"))
	if err != nil {
		setFlashError(c, err.Error())
	} else {
		setFlashSuccess(c, "Password changed.")
	}
	c.Redirect(http.StatusFound, "/dashboard/profile")
}

// clearSession removes the login state.
func clearSession(c *gin.Context) error {
	s := sessionRaw(c)
	s.Clear()
	return s.Save()
}
