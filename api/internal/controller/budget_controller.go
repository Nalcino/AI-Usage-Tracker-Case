package controller

import (
	"net/http"

	"github.com/Nalcino/AI-Usage-Tracker-Case/api/internal/model"
)

// getDashboard atende GET /developers/{developer_id}/dashboard.
func (c *Controller) getDashboard(w http.ResponseWriter, r *http.Request) {
	dashboard, err := c.service.Dashboard(r.Context(), r.PathValue("developer_id"), r.URL.Query().Get("month"))
	if err != nil {
		c.handleError(w, r, err)
		return
	}
	c.writeJSON(w, r, http.StatusOK, dashboard)
}

// getAccess atende GET /developers/{developer_id}/access.
func (c *Controller) getAccess(w http.ResponseWriter, r *http.Request) {
	access, err := c.service.Access(r.Context(), r.PathValue("developer_id"), r.URL.Query().Get("month"))
	if err != nil {
		c.handleError(w, r, err)
		return
	}
	c.writeJSON(w, r, http.StatusOK, access)
}

// getTeamUsage atende GET /admin/developers.
func (c *Controller) getTeamUsage(w http.ResponseWriter, r *http.Request) {
	team, err := c.service.TeamUsage(r.Context(), r.URL.Query().Get("month"))
	if err != nil {
		c.handleError(w, r, err)
		return
	}
	c.writeJSON(w, r, http.StatusOK, team)
}

// createDeveloper atende POST /admin/developers.
func (c *Controller) createDeveloper(w http.ResponseWriter, r *http.Request) {
	var input model.DeveloperInput
	if !c.readJSON(w, r, &input) {
		return
	}
	developer, err := c.service.RegisterDeveloper(r.Context(), input)
	if err != nil {
		c.handleError(w, r, err)
		return
	}
	c.writeJSON(w, r, http.StatusCreated, developer)
}

// updateLimit atende PUT /admin/developers/{developer_id}/limit.
func (c *Controller) updateLimit(w http.ResponseWriter, r *http.Request) {
	var input model.LimitInput
	if !c.readJSON(w, r, &input) {
		return
	}
	developer, err := c.service.ChangeLimit(r.Context(), r.PathValue("developer_id"), input)
	if err != nil {
		c.handleError(w, r, err)
		return
	}
	c.writeJSON(w, r, http.StatusOK, developer)
}

// createCredit atende POST /admin/developers/{developer_id}/credits.
func (c *Controller) createCredit(w http.ResponseWriter, r *http.Request) {
	var input model.CreditInput
	if !c.readJSON(w, r, &input) {
		return
	}
	credit, err := c.service.AddCredit(r.Context(), r.PathValue("developer_id"), input)
	if err != nil {
		c.handleError(w, r, err)
		return
	}
	c.writeJSON(w, r, http.StatusCreated, credit)
}
