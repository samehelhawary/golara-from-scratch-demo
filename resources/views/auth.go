package views

import (
	gauth "github.com/samehelhawary/golara-framework/auth"
	"github.com/samehelhawary/golara-framework/katana"

	"demo/app/models"
)

// userName is the signed-in user's name, for the navbar.
func userName(w *katana.Writer) string {
	c := ctxOf(w)
	if c == nil {
		return ""
	}
	u, err := gauth.User(c)
	if err != nil {
		return ""
	}
	if m, ok := u.(*models.User); ok {
		return m.Name
	}
	return ""
}
