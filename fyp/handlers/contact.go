package handlers

import (
	"net/http"
	"strings"
	"time"

	"github.com/labstack/echo/v4"
)

// ──────────────────────────── Public contact form ────────────────────────────

type contactPayload struct {
	Name         string `json:"name"`
	Email        string `json:"email"`
	Message      string `json:"message"`
	Website      string `json:"website"`        // honeypot — hidden field
	FormLoadedAt int64  `json:"form_loaded_at"` // time-trap — page load epoch ms
}

// ContactSubmit handles POST /api/contact (called by the portfolio form).
func (h *Handlers) ContactSubmit(c echo.Context) error {
	var p contactPayload
	if err := c.Bind(&p); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request."})
	}

	// Honeypot: bots fill hidden fields — accept silently, discard
	if strings.TrimSpace(p.Website) != "" {
		return c.JSON(http.StatusOK, map[string]bool{"ok": true})
	}

	// Time-trap: submission less than 2s after page load is a bot
	if p.FormLoadedAt <= 0 || time.Now().UnixMilli()-p.FormLoadedAt < 2000 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Sending too fast."})
	}

	name := strings.TrimSpace(p.Name)
	email := strings.TrimSpace(p.Email)
	message := strings.TrimSpace(p.Message)

	if name == "" || email == "" || message == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "All fields are required."})
	}
	// Light envelope checks (length caps, loose email shape)
	if len(name) > 200 || len(email) > 320 || len(message) > 5000 ||
		strings.ContainsAny(email, " \t\r\n") || !strings.Contains(email, "@") {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid input."})
	}

	if _, err := h.db.CreateContactMessage(name, email, message); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to save message."})
	}
	return c.JSON(http.StatusOK, map[string]bool{"ok": true})
}

// ──────────────────────────── Protected pages ────────────────────────────

// ListContactMessages handles GET /contacts.
func (h *Handlers) ListContactMessages(c echo.Context) error {
	messages, err := h.db.ListContactMessages()
	if err != nil {
		return echo.ErrInternalServerError
	}
	d := page("Contacts", "contacts")
	d["Messages"] = messages
	return h.render(c, http.StatusOK, "contacts/list", d)
}

// DeleteContactMessage handles POST /contacts/:id/delete.
func (h *Handlers) DeleteContactMessage(c echo.Context) error {
	id, err := parseID(c)
	if err != nil {
		return echo.ErrNotFound
	}
	_ = h.db.DeleteContactMessage(id)
	return redirectWithFlash(c, h, "/contacts", "Message deleted.")
}
