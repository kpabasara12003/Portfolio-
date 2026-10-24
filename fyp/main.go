package main

import (
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gorilla/sessions"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/user/research-portal/db"
	"github.com/user/research-portal/handlers"
	authmw "github.com/user/research-portal/middleware"
)

// ──────────────────────────── Template renderer ────────────────────────────

type Renderer struct {
	templates map[string]*template.Template
}

func (r *Renderer) Render(w io.Writer, name string, data interface{}, c echo.Context) error {
	tmpl, ok := r.templates[name]
	if !ok {
		return fmt.Errorf("template %q not found", name)
	}
	entry := "layout"
	if name == "login" {
		entry = "login"
	}
	return tmpl.ExecuteTemplate(w, entry, data)
}

var funcMap = template.FuncMap{
	"truncate": func(s string, n int) string {
		runes := []rune(s)
		if len(runes) <= n {
			return s
		}
		return string(runes[:n]) + "…"
	},
	"formatDate": func(t time.Time) string {
		if t.IsZero() {
			return ""
		}
		return t.Format("02 Jan 2006")
	},
	"safeHTML": func(s string) template.HTML {
		return template.HTML(s)
	},
	"nl2br": func(s string) template.HTML {
		escaped := template.HTMLEscapeString(s)
		return template.HTML(strings.ReplaceAll(escaped, "\n", "<br>"))
	},
	"add": func(a, b int) int { return a + b },
}

func buildRenderer() (*Renderer, error) {
	r := &Renderer{templates: make(map[string]*template.Template)}

	// Login is standalone — no layout
	lt, err := template.New("login").Funcs(funcMap).ParseFiles("templates/login.html")
	if err != nil {
		return nil, fmt.Errorf("login template: %w", err)
	}
	r.templates["login"] = lt

	// Pages that share the layout
	pages := map[string]string{
		"dashboard":      "templates/dashboard.html",
		"notes/list":     "templates/notes/list.html",
		"notes/edit":     "templates/notes/edit.html",
		"meetings/list":  "templates/meetings/list.html",
		"meetings/edit":  "templates/meetings/edit.html",
		"meetings/view":  "templates/meetings/view.html",
		"resources/list": "templates/resources/list.html",
		"resources/edit": "templates/resources/edit.html",
		"contacts/list":  "templates/contacts/list.html",
	}
	for name, pagePath := range pages {
		t, err := template.New("layout").Funcs(funcMap).ParseFiles(
			"templates/layout.html",
			pagePath,
		)
		if err != nil {
			return nil, fmt.Errorf("template %s: %w", name, err)
		}
		r.templates[name] = t
	}
	return r, nil
}

// ──────────────────────────── Main ────────────────────────────

func main() {
	dbPath := getenv("DB_PATH", "./data/portal.db")
	sessionSecret := getenv("SESSION_SECRET", "change-this-secret-32-characters!!")
	appPassword := getenv("APP_PASSWORD", "")
	port := getenv("PORT", "8080")

	if err := os.MkdirAll(filepath.Dir(dbPath), 0755); err != nil {
		log.Fatalf("mkdir data: %v", err)
	}

	database, err := db.Open(dbPath)
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer database.Close()

	if appPassword != "" {
		if err := handlers.EnsurePassword(database, appPassword); err != nil {
			log.Fatalf("set password: %v", err)
		}
		log.Println("Password hash updated from APP_PASSWORD")
	}

	store := sessions.NewCookieStore([]byte(sessionSecret))
	store.Options = &sessions.Options{
		Path:     "/",
		MaxAge:   60 * 32,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	}

	renderer, err := buildRenderer()
	if err != nil {
		log.Fatalf("templates: %v", err)
	}

	e := echo.New()
	e.HideBanner = true
	e.Renderer = renderer
	e.Use(middleware.LoggerWithConfig(middleware.LoggerConfig{
		Format: "${method} ${uri} ${status} ${latency_human}\n",
	}))
	e.Use(middleware.Recover())
	e.Static("/static", "static")

	h := handlers.New(database, store)

	// Public
	e.POST("/api/contact", h.ContactSubmit)
	e.GET("/login", h.LoginPage)
	e.POST("/login", h.LoginSubmit)
	e.POST("/logout", h.Logout)

	// Protected
	p := e.Group("", authmw.RequireAuth(store))
	p.GET("/dashboard", h.Dashboard)

	p.GET("/notes", h.ListNotes)
	p.GET("/notes/new", h.NewNote)
	p.POST("/notes", h.CreateNote)
	p.GET("/notes/:id", h.EditNote)
	p.POST("/notes/:id", h.UpdateNote)
	p.POST("/notes/:id/delete", h.DeleteNote)

	p.GET("/meetings", h.ListMeetings)
	p.GET("/meetings/new", h.NewMeeting)
	p.POST("/meetings", h.CreateMeeting)
	p.GET("/meetings/:id/view", h.ViewMeeting)
	p.GET("/meetings/:id", h.EditMeeting)
	p.POST("/meetings/:id", h.UpdateMeeting)
	p.POST("/meetings/:id/delete", h.DeleteMeeting)

	p.GET("/resources", h.ListResources)
	p.GET("/resources/new", h.NewResource)
	p.POST("/resources", h.CreateResource)
	p.GET("/resources/:id", h.EditResource)
	p.POST("/resources/:id", h.UpdateResource)
	p.POST("/resources/:id/delete", h.DeleteResource)

	p.GET("/contacts", h.ListContactMessages)
	p.POST("/contacts/:id/delete", h.DeleteContactMessage)

	log.Printf("Listening on :%s", port)
	e.Logger.Fatal(e.Start(":" + port))
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
