package policies

import (
	"context"

	"github.com/samehelhawary/golara-framework/auth/gate"

	models "demo/app/models"
)

// IdeaPolicy authorizes actions on models.Idea. Run
// "golara gen policies" after changing its methods.
type IdeaPolicy struct{}

// View determines whether the user can view the idea.
func (IdeaPolicy) View(ctx context.Context, user *models.User, idea *models.Idea) gate.Response {
	return gate.When(user.ID == idea.UserID)
}

// Create determines whether the user can create ideas.
func (IdeaPolicy) Create(ctx context.Context, user *models.User) gate.Response {
	return gate.Allow()
}

// Update determines whether the user can update the idea.
func (IdeaPolicy) Update(ctx context.Context, user *models.User, idea *models.Idea) gate.Response {
	return gate.When(user.ID == idea.UserID)
}

// Delete determines whether the user can delete the idea.
func (IdeaPolicy) Delete(ctx context.Context, user *models.User, idea *models.Idea) gate.Response {
	return gate.When(user.ID == idea.UserID)
}
