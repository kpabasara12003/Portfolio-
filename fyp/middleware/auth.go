package middleware

import (
	"net/http"

	"github.com/gorilla/sessions"
	"github.com/labstack/echo/v4"
)

const sessionName = "portal-session"

// RequireAuth checks for a valid session. Redirects to /login if unauthenticated.
func RequireAuth(store *sessions.CookieStore) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			sess, err := store.Get(c.Request(), sessionName)
			if err != nil || sess.Values["authenticated"] != true {
				return c.Redirect(http.StatusFound, "/login")
			}
			return next(c)
		}
	}
}
