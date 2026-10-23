package handlers

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/user/research-portal/db"
)

// ListResources handles GET /resources.
func (h *Handlers) ListResources(c echo.Context) error {
	groups, err := h.db.ListResourceGroups()
	if err != nil {
		return echo.ErrInternalServerError
	}
	d := page("Resources", "resources")
	d["Groups"] = groups
	return h.render(c, http.StatusOK, "resources/list", d)
}

// NewResource handles GET /resources/new.
func (h *Handlers) NewResource(c echo.Context) error {
	d := page("New Resource", "resources")
	d["IsNew"] = true
	d["Resource"] = &db.Resource{Category: "Other"}
	return h.render(c, http.StatusOK, "resources/edit", d)
}

// CreateResource handles POST /resources.
func (h *Handlers) CreateResource(c echo.Context) error {
	_, err := h.db.CreateResource(
		c.FormValue("title"),
		c.FormValue("url"),
		c.FormValue("description"),
		c.FormValue("category"),
	)
	if err != nil {
		return echo.ErrInternalServerError
	}
	return redirectWithFlash(c, h, "/resources", "Resource added.")
}

// EditResource handles GET /resources/:id.
func (h *Handlers) EditResource(c echo.Context) error {
	id, err := parseID(c)
	if err != nil {
		return echo.ErrNotFound
	}
	r, err := h.db.GetResource(id)
	if err != nil {
		return echo.ErrNotFound
	}
	d := page("Edit Resource", "resources")
	d["IsNew"] = false
	d["Resource"] = r
	return h.render(c, http.StatusOK, "resources/edit", d)
}

// UpdateResource handles POST /resources/:id.
func (h *Handlers) UpdateResource(c echo.Context) error {
	id, err := parseID(c)
	if err != nil {
		return echo.ErrNotFound
	}
	if err := h.db.UpdateResource(id,
		c.FormValue("title"),
		c.FormValue("url"),
		c.FormValue("description"),
		c.FormValue("category"),
	); err != nil {
		return echo.ErrInternalServerError
	}
	return redirectWithFlash(c, h, "/resources", "Resource updated.")
}

// DeleteResource handles POST /resources/:id/delete.
func (h *Handlers) DeleteResource(c echo.Context) error {
	id, err := parseID(c)
	if err != nil {
		return echo.ErrNotFound
	}
	_ = h.db.DeleteResource(id)
	return redirectWithFlash(c, h, "/resources", "Resource deleted.")
}
