// Package providers holds the application's service providers.
package providers

import (
	"context"

	"github.com/samehelhawary/golara-framework/auth/gate"
	"github.com/samehelhawary/golara-framework/foundation"

	"demo/app/models"
	"demo/app/policies"
)

// AppServiceProvider registers and boots the application's services.
type AppServiceProvider struct{}

// Register registers services.
func (AppServiceProvider) Register(ctx context.Context, app *foundation.App) error {
	// The "users" provider of config/auth signs in models.User.
	foundation.AuthModel[*models.User](app, "User")
	return nil
}

// Boot bootstraps services.
func (AppServiceProvider) Boot(ctx context.Context, app *foundation.App) error {
	app.Gate().Define("view-admin", gate.Func(func(ctx context.Context, u *models.User) gate.Response {
		return gate.When(u.Admin)
	}))
	policies.RegisterPolicies(app.Gate())
	return nil
}
