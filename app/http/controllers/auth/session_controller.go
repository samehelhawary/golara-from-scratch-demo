package auth

import (
	"github.com/samehelhawary/golara-framework/auth"
	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/foundation"
	"github.com/samehelhawary/golara-framework/http"
	"github.com/samehelhawary/golara-framework/validation"

	"demo/app/http/controllers"
	"demo/app/models"
	"demo/resources/views"
)

// SessionController handles HTTP requests. Register its methods as route
// handlers, such as r.Get("/path", auth.SessionController{}.Index).
type SessionController struct{ controllers.Controller }

// Create shows the sign-in form.
func (SessionController) Create(c *http.Ctx) error {
	return http.RenderView(c, 200, views.AuthLogin, views.AuthLoginData{})
}

// Store signs a user in.
func (SessionController) Store(c *http.Ctx) error {
	data, err := validation.ValidateRequest(c, validation.Rules{
		"email":    "required|email",
		"password": "required|string",
	})
	if err != nil {
		return err
	}

	user, found, err := strata.Query[*models.User](c).
		Where(models.UserColEmail, data["email"]).
		First(c)
	if err != nil {
		return err
	}
	if !found || !foundation.FromContext(c).Hash().Check(data["password"].(string), user.Password) {
		return validation.NewError(map[string][]string{
			"email": {"These credentials do not match our records."},
		})
	}

	if err := c.Session().Regenerate(); err != nil {
		return err
	}
	g, err := auth.Stateful(c)
	if err != nil {
		return err
	}
	if err := g.Login(user, false); err != nil {
		return err
	}
	return c.Redirect(302, "/ideas")
}

// Destroy signs the user out.
func (SessionController) Destroy(c *http.Ctx) error {
	g, err := auth.Stateful(c)
	if err != nil {
		return err
	}
	if err := g.Logout(); err != nil {
		return err
	}
	if err := c.Session().Invalidate(); err != nil {
		return err
	}
	c.Session().RegenerateToken()
	return c.Redirect(302, "/")
}
