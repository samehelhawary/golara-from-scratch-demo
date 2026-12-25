package feature

import "testing"

func TestUserCanRegister(t *testing.T) {
	app := newApp(t)

	app.Post("/register", map[string]any{
		"name":                  "Alice",
		"email":                 "alice@example.com",
		"password":              "Password123!",
		"password_confirmation": "Password123!",
	}).AssertRedirect("/ideas")

	app.AssertDatabaseHas("users", map[string]any{"email": "alice@example.com"})
}
