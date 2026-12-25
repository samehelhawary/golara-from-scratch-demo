package feature

import (
	"testing"

	gtest "github.com/samehelhawary/golara-framework/testing"
	"github.com/samehelhawary/golara-framework/vite"

	"demo/bootstrap"
)

// newApp boots the application for one test. The schema is migrated
// once, and each test's changes are rolled back when it ends.
func newApp(t *testing.T) *gtest.App {
	vite.Fake(t)
	return gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
}
