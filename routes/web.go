// Package routes registers the application's routes and console
// commands: the source framework's routes/*.php.
package routes

import (
	"github.com/samehelhawary/golara-framework/http"
	"github.com/samehelhawary/golara-framework/log"
	"github.com/samehelhawary/golara-framework/routing"

	"demo/resources/views"
)

// Web registers the web routes: the source framework's routes/web.php.
// They run with the "web" middleware group (sessions, cookies, CSRF).
func Web(r *routing.Router) {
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
		return http.RenderView(c, 200, views.Ideas, views.IdeasData{Ideas: sessionIdeas(c)})
	})

	r.Post("/ideas", func(c *http.Ctx) error {
		ideas := sessionIdeas(c)
		if description := c.InputString("description"); description != "" {
			ideas = append(ideas, description)
		}
		c.Session().Put("ideas", ideas)

		return c.Redirect(302, "/ideas")
	})
}

// sessionIdeas reads the ideas saved in the session. The session is stored
// as JSON, so a []string comes back as []any on the next request.
func sessionIdeas(c *http.Ctx) []string {
	saved, _ := c.Session().Get("ideas")
	var ideas []string
	switch list := saved.(type) {
	case []string:
		ideas = append(ideas, list...)
	case []any:
		for _, idea := range list {
			if s, ok := idea.(string); ok {
				ideas = append(ideas, s)
			}
		}
	}
	return ideas
}
