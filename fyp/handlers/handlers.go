package handlers

import (
	"fmt"
	"net/http"

	"github.com/gorilla/sessions"
	"github.com/labstack/echo/v4"
	"github.com/user/research-portal/db"
)

const sessionName = "portal-session"

// Handlers holds shared dependencies.
type Handlers struct {
	db    *db.DB
	store *sessions.CookieStore
}

// New constructs a Handlers instance.
func New(database *db.DB, store *sessions.CookieStore) *Handlers {
	return &Handlers{db: database, store: store}
}

// ──────────────────────────── Session helpers ────────────────────────────

func (h *Handlers) getSession(c echo.Context) (*sessions.Session, error) {
	return h.store.Get(c.Request(), sessionName)
}

func (h *Handlers) setFlash(c echo.Context, msg string) {
	sess, _ := h.getSession(c)
	sess.AddFlash(msg)
	_ = sess.Save(c.Request(), c.Response())
}

func (h *Handlers) popFlash(c echo.Context) string {
	sess, _ := h.getSession(c)
	flashes := sess.Flashes()
	if len(flashes) > 0 {
		_ = sess.Save(c.Request(), c.Response())
		return fmt.Sprint(flashes[0])
	}
	return ""
}

// ──────────────────────────── Render helper ────────────────────────────

// render wraps c.Render, injecting the flash message into data.
func (h *Handlers) render(c echo.Context, code int, tmpl string, data map[string]interface{}) error {
	if flash := h.popFlash(c); flash != "" {
		data["Flash"] = flash
	}
	return c.Render(code, tmpl, data)
}

// page builds a base data map used by every protected page.
func page(title, active string) map[string]interface{} {
	return map[string]interface{}{
		"Title":      title,
		"ActivePage": active,
	}
}

// ──────────────────────────── Error helper ────────────────────────────

func httpErr(c echo.Context, code int, msg string) error {
	return c.String(code, msg)
}

// ──────────────────────────── ID helper ────────────────────────────

func parseID(c echo.Context) (int64, error) {
	var id int64
	_, err := fmt.Sscan(c.Param("id"), &id)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("invalid id")
	}
	return id, nil
}

func redirectWithFlash(c echo.Context, h *Handlers, url, flash string) error {
	h.setFlash(c, flash)
	return c.Redirect(http.StatusFound, url)
}
