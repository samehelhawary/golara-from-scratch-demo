package auth

import (
	"github.com/samehelhawary/golara-framework/auth"
	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/foundation"
	"github.com/samehelhawary/golara-framework/http"
	"github.com/samehelhawary/golara-framework/validation"
	"github.com/samehelhawary/golara-framework/validation/rule"

	"demo/app/http/controllers"
	"demo/app/models"
	"demo/resources/views"
)

// RegisteredUserController handles HTTP requests. Register its methods as route
// handlers, such as r.Get("/path", auth.RegisteredUserController{}.Index).
type RegisteredUserController struct{ controllers.Controller }

// Create shows the registration form.
func (RegisteredUserController) Create(c *http.Ctx) error {
	return http.RenderView(c, 200, views.AuthRegister, views.AuthRegisterData{})
}

// Store registers a new user and signs them in.
func (RegisteredUserController) Store(c *http.Ctx) error {
	data, err := validation.ValidateRequest(c, validation.Rules{
		"name":     "required|string|max:255",
		"email":    "required|email|unique:users,email",
		"password": []any{"required", "confirmed", rule.Password(8)},
	})
	if err != nil {
		return err
	}

	hashed, err := foundation.FromContext(c).Hash().Make(data["password"].(string))
	if err != nil {
		return err
	}
	user := &models.User{Name: data["name"].(string), Email: data["email"].(string), Password: hashed}
	if err := strata.Create(c, user); err != nil {
		return err
	}

	g, err := auth.Stateful(c)
	if err != nil {
		return err
	}
	if err := g.Login(user, false); err != nil {
		return err
	}
	if err := c.Session().Regenerate(); err != nil {
		return err
	}
	return c.Redirect(302, "/ideas")
}
