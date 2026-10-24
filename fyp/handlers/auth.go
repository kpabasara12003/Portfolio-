package handlers

import (
	"database/sql"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/labstack/echo/v4"
	"golang.org/x/crypto/bcrypt"
)

// ══════════════════════════════════════════════
//  IP-based block tracker
//  — 2 failures  → block for 15 min
//  — success      → clear record
// ══════════════════════════════════════════════

const (
	maxFailures   = 2
	blockDuration = 15 * time.Minute
)

type ipRecord struct {
	failures  int
	blocked   bool
	blockedAt time.Time
}

var (
	ipMu     sync.Mutex
	ipBlocks = make(map[string]*ipRecord)
)

// isBlocked returns (blocked, minutesRemaining).
func isBlocked(ip string) (bool, int) {
	ipMu.Lock()
	defer ipMu.Unlock()
	r, ok := ipBlocks[ip]
	if !ok || !r.blocked {
		return false, 0
	}
	rem := time.Until(r.blockedAt.Add(blockDuration))
	if rem <= 0 {
		r.blocked = false
		r.failures = 0
		return false, 0
	}
	return true, int(rem.Minutes()) + 1
}

func recordFailure(ip string) {
	ipMu.Lock()
	defer ipMu.Unlock()
	r, ok := ipBlocks[ip]
	if !ok {
		r = &ipRecord{}
		ipBlocks[ip] = r
	}
	r.failures++
	if r.failures >= maxFailures {
		r.blocked = true
		r.blockedAt = time.Now()
	}
}

func clearRecord(ip string) {
	ipMu.Lock()
	defer ipMu.Unlock()
	delete(ipBlocks, ip)
}

// ══════════════════════════════════════════════
//  EnsurePassword — called at startup
// ══════════════════════════════════════════════

func EnsurePassword(database interface {
	SetSetting(key, value string) error
}, plain string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return database.SetSetting("password_hash", string(hash))
}

// ══════════════════════════════════════════════
//  Handlers
// ══════════════════════════════════════════════

func (h *Handlers) LoginPage(c echo.Context) error {
	return c.Render(http.StatusOK, "login", map[string]interface{}{})
}

func (h *Handlers) LoginSubmit(c echo.Context) error {
	// ── Honeypot check (bots fill hidden fields; humans don't)
	if c.FormValue("hp_url") != "" {
		// Silently fail — don't tell bot what happened
		time.Sleep(800 * time.Millisecond)
		return c.Render(http.StatusOK, "login", map[string]interface{}{
			"Error": "Incorrect password.",
		})
	}

	ip := c.RealIP()

	// ── IP block check
	if blocked, mins := isBlocked(ip); blocked {
		return c.Render(http.StatusTooManyRequests, "login", map[string]interface{}{
			"Error": fmt.Sprintf("Access locked after too many failed attempts. Try again in %d minute(s).", mins),
		})
	}

	// ── Password check
	password := c.FormValue("password")
	hash, err := h.db.GetSetting("password_hash")
	if err == sql.ErrNoRows || hash == "" {
		return c.Render(http.StatusOK, "login", map[string]interface{}{
			"Error": "No password configured. Set APP_PASSWORD in your environment and restart.",
		})
	}
	if err != nil {
		return c.Render(http.StatusInternalServerError, "login", map[string]interface{}{
			"Error": "Server error. Please try again.",
		})
	}

	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
		recordFailure(ip)
		// Check if just got blocked
		if blocked, mins := isBlocked(ip); blocked {
			return c.Render(http.StatusTooManyRequests, "login", map[string]interface{}{
				"Error": fmt.Sprintf("Too many failed attempts. Access locked for %d minute(s).", mins),
			})
		}
		return c.Render(http.StatusOK, "login", map[string]interface{}{
			"Error": "Incorrect password.",
		})
	}

	// ── Success
	clearRecord(ip)
	sess, _ := h.getSession(c)
	sess.Values["authenticated"] = true
	_ = sess.Save(c.Request(), c.Response())
	return c.Redirect(http.StatusFound, "/dashboard")
}

func (h *Handlers) Logout(c echo.Context) error {
	sess, _ := h.getSession(c)
	sess.Values["authenticated"] = false
	sess.Options.MaxAge = -1
	_ = sess.Save(c.Request(), c.Response())
	return c.Redirect(http.StatusFound, "/login")
}
