package feature

import (
	"testing"

	"github.com/samehelhawary/golara-framework/database/strata"

	"demo/app/models"
)

func TestGuestCannotViewIdeas(t *testing.T) {
	app := newApp(t)

	app.Get("/ideas").AssertRedirect("/login")
}

func TestUserCanCreateIdea(t *testing.T) {
	app := newApp(t)
	user := &models.User{Name: "Alice", Email: "alice@example.com", Password: "secret"}
	if err := strata.Create(app.Context(), user); err != nil {
		t.Fatal(err)
	}

	app.ActingAs(user).Post("/ideas", map[string]any{"description": "Build a Golara course"}).
		AssertRedirect("/ideas")

	app.AssertDatabaseHas("ideas", map[string]any{"description": "Build a Golara course"})
	app.ActingAs(user).Get("/ideas").AssertSee("Build a Golara course")
}
