// Package feature holds the application's feature tests: HTTP requests
// against the booted application (the source framework's tests/Feature).
package feature

import (
	"testing"

	gtest "github.com/samehelhawary/golara-framework/testing"
	"github.com/samehelhawary/golara-framework/vite"

	"demo/bootstrap"
)

// A basic feature test example.
func TestTheApplicationReturnsASuccessfulResponse(t *testing.T) {
	vite.Fake(t)
	app := gtest.NewApp(t, bootstrap.App)

	app.Get("/").AssertOk().AssertSee("Hello, friend")
}
