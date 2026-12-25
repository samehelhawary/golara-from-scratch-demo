// Package routes registers the application's routes and console
// commands: the source framework's routes/*.php.
package routes

import (
	"io/fs"
	"path/filepath"

	"github.com/samehelhawary/golara-framework/database/strata/routebind"
	"github.com/samehelhawary/golara-framework/errors"
	"github.com/samehelhawary/golara-framework/http"
	"github.com/samehelhawary/golara-framework/log"
	"github.com/samehelhawary/golara-framework/routing"
	"github.com/samehelhawary/golara-framework/vite"

	"demo/app/http/controllers"
	gauth "demo/app/http/controllers/auth"
	"demo/app/models"
	"demo/resources/views"
)

// Web registers the web routes: the source framework's routes/web.php.
// They run with the "web" middleware group (sessions, cookies, CSRF).
func Web(r *routing.Router) {
	routebind.Model[*models.Idea](r, "idea")

	r.Get("/", func(c *http.Ctx) error {
		tasks := []string{"Go to the market", "Walk the dog", "Watch a Golara lesson"}
		log.Debug(c, "tasks loaded", "tasks", tasks)

		return http.RenderView(c, 200, views.Welcome, views.WelcomeData{
			Greeting: "Hello",
			Person:   c.Query("person", "friend"),
			Tasks:    tasks,
		})
	}).As("home")

	r.Get("/about", func(c *http.Ctx) error {
		return c.View(200, "about", nil)
	})

	r.Get("/contact", func(c *http.Ctx) error {
		return http.RenderView(c, 200, views.Contact, views.ContactData{})
	})

	r.Middleware("auth").Group(func(r *routing.Router) {
		r.Resource("ideas", controllers.IdeaController{})
	})

	r.Group(func(r *routing.Router) {
		r.Get("/register", gauth.RegisteredUserController{}.Create).As("register")
		r.Post("/register", gauth.RegisteredUserController{}.Store)
		r.Get("/login", gauth.SessionController{}.Create).As("login")
		r.Post("/login", gauth.SessionController{}.Store)
	}, routing.Middleware("guest"))

	r.Get("/admin", func(c *http.Ctx) error {
		return http.RenderView(c, 200, views.Admin, views.AdminData{})
	}).Middleware("can:view-admin").As("admin")

	r.Post("/logout", gauth.SessionController{}.Destroy).Middleware("auth").As("logout")

	// The assets "npm run build" writes to public/build. In production
	// a web server or CDN usually serves them instead.
	r.WithoutMiddleware("web").Get("/build/{path}", func(c *http.Ctx) error {
		p := c.Param("path")
		if !fs.ValidPath(p) {
			return errors.Abort(404)
		}
		return c.File(filepath.Join(vite.Default().Config().PublicPath, "build", filepath.FromSlash(p)))
	}).Where("path", ".*")
}
