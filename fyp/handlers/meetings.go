package handlers

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/user/research-portal/db"
)

// ListMeetings handles GET /meetings.
func (h *Handlers) ListMeetings(c echo.Context) error {
	meetings, err := h.db.ListMeetings()
	if err != nil {
		return echo.ErrInternalServerError
	}
	d := page("Meetings", "meetings")
	d["Meetings"] = meetings
	return h.render(c, http.StatusOK, "meetings/list", d)
}

// NewMeeting handles GET /meetings/new.
func (h *Handlers) NewMeeting(c echo.Context) error {
	d := page("New Meeting", "meetings")
	d["IsNew"] = true
	d["Meeting"] = &db.Meeting{}
	return h.render(c, http.StatusOK, "meetings/edit", d)
}

// CreateMeeting handles POST /meetings.
func (h *Handlers) CreateMeeting(c echo.Context) error {
	_, err := h.db.CreateMeeting(
		c.FormValue("title"),
		c.FormValue("meeting_date"),
		c.FormValue("agenda"),
		c.FormValue("discussion"),
		c.FormValue("feedback"),
		c.FormValue("decisions"),
	)
	if err != nil {
		return echo.ErrInternalServerError
	}
	return redirectWithFlash(c, h, "/meetings", "Meeting created.")
}

// ViewMeeting handles GET /meetings/:id/view — read-only formatted view.
func (h *Handlers) ViewMeeting(c echo.Context) error {
	id, err := parseID(c)
	if err != nil {
		return echo.ErrNotFound
	}
	m, err := h.db.GetMeeting(id)
	if err != nil {
		return echo.ErrNotFound
	}
	d := page(m.Title, "meetings")
	d["Meeting"] = m
	return h.render(c, http.StatusOK, "meetings/view", d)
}

// EditMeeting handles GET /meetings/:id.
func (h *Handlers) EditMeeting(c echo.Context) error {
	id, err := parseID(c)
	if err != nil {
		return echo.ErrNotFound
	}
	m, err := h.db.GetMeeting(id)
	if err != nil {
		return echo.ErrNotFound
	}
	d := page("Edit Meeting", "meetings")
	d["IsNew"] = false
	d["Meeting"] = m
	return h.render(c, http.StatusOK, "meetings/edit", d)
}

// UpdateMeeting handles POST /meetings/:id.
func (h *Handlers) UpdateMeeting(c echo.Context) error {
	id, err := parseID(c)
	if err != nil {
		return echo.ErrNotFound
	}
	if err := h.db.UpdateMeeting(id,
		c.FormValue("title"),
		c.FormValue("meeting_date"),
		c.FormValue("agenda"),
		c.FormValue("discussion"),
		c.FormValue("feedback"),
		c.FormValue("decisions"),
	); err != nil {
		return echo.ErrInternalServerError
	}
	return redirectWithFlash(c, h, "/meetings", "Meeting updated.")
}

// DeleteMeeting handles POST /meetings/:id/delete.
func (h *Handlers) DeleteMeeting(c echo.Context) error {
	id, err := parseID(c)
	if err != nil {
		return echo.ErrNotFound
	}
	_ = h.db.DeleteMeeting(id)
	return redirectWithFlash(c, h, "/meetings", "Meeting deleted.")
}
