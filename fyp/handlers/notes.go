package handlers

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/user/research-portal/db"
)

// ListNotes handles GET /notes.
func (h *Handlers) ListNotes(c echo.Context) error {
	q := c.QueryParam("q")
	notes, err := h.db.ListNotes(q)
	if err != nil {
		return echo.ErrInternalServerError
	}
	d := page("Notes", "notes")
	d["Notes"] = notes
	d["Search"] = q
	return h.render(c, http.StatusOK, "notes/list", d)
}

// NewNote handles GET /notes/new.
func (h *Handlers) NewNote(c echo.Context) error {
	d := page("New Note", "notes")
	d["IsNew"] = true
	d["Note"] = &db.Note{Visibility: "shared"}
	return h.render(c, http.StatusOK, "notes/edit", d)
}

// CreateNote handles POST /notes.
func (h *Handlers) CreateNote(c echo.Context) error {
	id, err := h.db.CreateNote(
		c.FormValue("title"),
		c.FormValue("content"),
		c.FormValue("tags"),
		c.FormValue("visibility"),
	)
	if err != nil {
		d := page("New Note", "notes")
		d["IsNew"] = true
		d["Note"] = &db.Note{
			Title:      c.FormValue("title"),
			Content:    c.FormValue("content"),
			Tags:       c.FormValue("tags"),
			Visibility: c.FormValue("visibility"),
		}
		d["Error"] = "Could not save note."
		return h.render(c, http.StatusInternalServerError, "notes/edit", d)
	}
	_ = id
	return redirectWithFlash(c, h, "/notes", "Note created.")
}

// EditNote handles GET /notes/:id.
func (h *Handlers) EditNote(c echo.Context) error {
	id, err := parseID(c)
	if err != nil {
		return echo.ErrNotFound
	}
	note, err := h.db.GetNote(id)
	if err != nil {
		return echo.ErrNotFound
	}
	d := page("Edit Note", "notes")
	d["IsNew"] = false
	d["Note"] = note
	return h.render(c, http.StatusOK, "notes/edit", d)
}

// UpdateNote handles POST /notes/:id.
func (h *Handlers) UpdateNote(c echo.Context) error {
	id, err := parseID(c)
	if err != nil {
		return echo.ErrNotFound
	}
	if err := h.db.UpdateNote(id,
		c.FormValue("title"),
		c.FormValue("content"),
		c.FormValue("tags"),
		c.FormValue("visibility"),
	); err != nil {
		return echo.ErrInternalServerError
	}
	return redirectWithFlash(c, h, "/notes", "Note updated.")
}

// DeleteNote handles POST /notes/:id/delete.
func (h *Handlers) DeleteNote(c echo.Context) error {
	id, err := parseID(c)
	if err != nil {
		return echo.ErrNotFound
	}
	_ = h.db.DeleteNote(id)
	return redirectWithFlash(c, h, "/notes", "Note deleted.")
}
