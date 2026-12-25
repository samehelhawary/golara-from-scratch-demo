// Package notifications holds the application's notifications.
package notifications

import (
	"context"
	"strconv"

	"github.com/samehelhawary/golara-framework/config"
	"github.com/samehelhawary/golara-framework/foundation"
	"github.com/samehelhawary/golara-framework/notify"
)

// IdeaPublished tells a user that their new idea is live.
type IdeaPublished struct {
	IdeaID      int64
	Description string
}

// Via sends it by mail.
func (n IdeaPublished) Via(ctx context.Context, notifiable any) []string {
	return []string{notify.Mail}
}

// ToMail is the email. The link is absolute: a relative one means
// nothing inside an email client.
func (n IdeaPublished) ToMail(ctx context.Context, notifiable any) (notify.MailContent, error) {
	base := config.Get[string](foundation.FromContext(ctx).Config(), "app.url")
	url := base + "/ideas/" + strconv.FormatInt(n.IdeaID, 10)

	return notify.NewMail().
		WithSubject("Idea Published").
		Line("Your new idea is live: "+n.Description).
		Action("View Idea", url), nil
}
