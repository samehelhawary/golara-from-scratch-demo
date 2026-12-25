// Package routes registers the application's routes and console
// commands: the source framework's routes/*.php.
package routes

import (
	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/database/strata/routebind"
	"github.com/samehelhawary/golara-framework/http"
	"github.com/samehelhawary/golara-framework/log"
	"github.com/samehelhawary/golara-framework/routing"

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

	r.Get("/ideas", func(c *http.Ctx) error {
		ideas, err := strata.Query[*models.Idea](c).Latest().Get(c)
		if err != nil {
			return err
		}
		return http.RenderView(c, 200, views.Ideas, views.IdeasData{Ideas: ideas})
	})

	r.Post("/ideas", func(c *http.Ctx) error {
		if description := c.InputString("description"); description != "" {
			idea := &models.Idea{Description: description, State: "pending"}
			if err := strata.Create(c, idea); err != nil {
				return err
			}
		}

		return c.Redirect(302, "/ideas")
	})

	r.Get("/ideas/{idea}", func(c *http.Ctx) error {
		idea, _ := routebind.Get[*models.Idea](c, "idea")
		return http.RenderView(c, 200, views.IdeasShow, views.IdeasShowData{Idea: idea})
	}).As("ideas.show")

	r.Get("/ideas/{idea}/edit", func(c *http.Ctx) error {
		idea, _ := routebind.Get[*models.Idea](c, "idea")
		return http.RenderView(c, 200, views.IdeasEdit, views.IdeasEditData{Idea: idea})
	}).As("ideas.edit")

	r.Patch("/ideas/{idea}", func(c *http.Ctx) error {
		idea, _ := routebind.Get[*models.Idea](c, "idea")
		idea.Description = c.InputString("description")
		if err := strata.Save(c, idea); err != nil {
			return err
		}
		return routing.Redirect(c).Route("ideas.show", idea.ID).Send()
	}).As("ideas.update")

	r.Delete("/ideas/{idea}", func(c *http.Ctx) error {
		idea, _ := routebind.Get[*models.Idea](c, "idea")
		if err := strata.Delete(c, idea); err != nil {
			return err
		}
		return c.Redirect(302, "/ideas")
	}).As("ideas.destroy")
}
