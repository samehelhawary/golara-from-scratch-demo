package controllers

import (
	"github.com/samehelhawary/golara-framework/auth"
	"github.com/samehelhawary/golara-framework/auth/gate"
	"github.com/samehelhawary/golara-framework/bus"
	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/database/strata/routebind"
	"github.com/samehelhawary/golara-framework/http"
	"github.com/samehelhawary/golara-framework/notify"
	"github.com/samehelhawary/golara-framework/routing"
	"github.com/samehelhawary/golara-framework/validation"

	"demo/app/http/requests"
	"demo/app/jobs"
	"demo/app/models"
	"demo/app/notifications"
	"demo/resources/views"
)

// IdeaController is a resource controller: register it with
// r.Resource("ideas", controllers.IdeaController{}).
type IdeaController struct{ Controller }

// Index displays a listing of the resource.
func (IdeaController) Index(c *http.Ctx) error {
	user, _ := auth.UserAs[*models.User](c)
	ideas, err := models.UserRel.Ideas.Query(c, user).Latest().Get(c)
	if err != nil {
		return err
	}
	return http.RenderView(c, 200, views.Ideas, views.IdeasData{Ideas: ideas})
}

// Create shows the form for creating a new resource.
func (IdeaController) Create(c *http.Ctx) error {
	if err := gate.Authorize(c, "create", gate.Type[*models.Idea]()); err != nil {
		return err
	}
	return http.RenderView(c, 200, views.IdeasCreate, views.IdeasCreateData{})
}

// Store stores a newly created resource in storage.
func (IdeaController) Store(c *http.Ctx) error {
	if err := gate.Authorize(c, "create", gate.Type[*models.Idea]()); err != nil {
		return err
	}
	req, err := validation.Validated[requests.StoreIdeaRequest](c)
	if err != nil {
		return err
	}

	user, _ := auth.UserAs[*models.User](c)
	idea := &models.Idea{UserID: user.ID, Description: req.Description, State: "pending"}
	if err := strata.Create(c, idea); err != nil {
		return err
	}
	published := notifications.IdeaPublished{IdeaID: idea.ID, Description: idea.Description}
	if err := notify.Send(c, user, published); err != nil {
		return err
	}
	if err := bus.Dispatch(c, jobs.LogIdeaCreated{IdeaID: idea.ID}); err != nil {
		return err
	}
	return c.Redirect(302, "/ideas")
}

// Show displays the specified resource.
func (IdeaController) Show(c *http.Ctx) error {
	idea, _ := routebind.Get[*models.Idea](c, "idea")
	if err := gate.Authorize(c, "view", idea); err != nil {
		return err
	}
	owner, _, err := models.IdeaRel.User.First(c, idea)
	if err != nil {
		return err
	}
	return http.RenderView(c, 200, views.IdeasShow, views.IdeasShowData{Idea: idea, Owner: owner})
}

// Edit shows the form for editing the specified resource.
func (IdeaController) Edit(c *http.Ctx) error {
	idea, _ := routebind.Get[*models.Idea](c, "idea")
	if err := gate.Authorize(c, "update", idea); err != nil {
		return err
	}
	return http.RenderView(c, 200, views.IdeasEdit, views.IdeasEditData{Idea: idea})
}

// Update updates the specified resource in storage.
func (IdeaController) Update(c *http.Ctx) error {
	idea, _ := routebind.Get[*models.Idea](c, "idea")
	if err := gate.Authorize(c, "update", idea); err != nil {
		return err
	}
	idea.Description = c.InputString("description")
	if err := strata.Save(c, idea); err != nil {
		return err
	}
	return routing.Redirect(c).Route("ideas.show", idea.ID).Send()
}

// Destroy removes the specified resource from storage.
func (IdeaController) Destroy(c *http.Ctx) error {
	idea, _ := routebind.Get[*models.Idea](c, "idea")
	if err := gate.Authorize(c, "delete", idea); err != nil {
		return err
	}
	if err := strata.Delete(c, idea); err != nil {
		return err
	}
	return c.Redirect(302, "/ideas")
}
