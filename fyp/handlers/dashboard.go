package handlers

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

// Dashboard handles GET /.
func (h *Handlers) Dashboard(c echo.Context) error {
	notes, _ := h.db.RecentNotes(5)
	meetings, _ := h.db.RecentMeetings(3)
	resources, _ := h.db.RecentResources(5)

	d := page("Dashboard", "dashboard")
	d["Notes"] = notes
	d["Meetings"] = meetings
	d["Resources"] = resources
	return h.render(c, http.StatusOK, "dashboard", d)
}
