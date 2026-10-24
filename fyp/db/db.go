package db

import (
	"database/sql"
	"time"

	_ "modernc.org/sqlite"
)

// DB wraps sql.DB with helper methods.
type DB struct{ *sql.DB }

// ──────────────────────────── Models ────────────────────────────

type Note struct {
	ID         int64
	Title      string
	Content    string
	Tags       string
	Visibility string
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

type Meeting struct {
	ID          int64
	Title       string
	MeetingDate string
	Agenda      string
	Discussion  string
	Feedback    string
	Decisions   string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type Resource struct {
	ID          int64
	Title       string
	URL         string
	Description string
	Category    string
	CreatedAt   time.Time
}

type ResourceGroup struct {
	Category  string
	Resources []Resource
}

type ContactMessage struct {
	ID        int64
	Name      string
	Email     string
	Message   string
	CreatedAt time.Time
}

// ──────────────────────────── Open / Migrate ────────────────────────────

func Open(path string) (*DB, error) {
	d, err := sql.Open("sqlite", path+"?_journal=WAL&_timeout=5000")
	if err != nil {
		return nil, err
	}
	db := &DB{d}
	return db, db.migrate()
}

func (db *DB) migrate() error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS settings (
			key   TEXT PRIMARY KEY,
			value TEXT NOT NULL DEFAULT ''
		)`,
		`CREATE TABLE IF NOT EXISTS notes (
			id         INTEGER PRIMARY KEY AUTOINCREMENT,
			title      TEXT NOT NULL DEFAULT '',
			content    TEXT NOT NULL DEFAULT '',
			tags       TEXT NOT NULL DEFAULT '',
			visibility TEXT NOT NULL DEFAULT 'shared',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS meetings (
			id           INTEGER PRIMARY KEY AUTOINCREMENT,
			title        TEXT NOT NULL DEFAULT '',
			meeting_date TEXT NOT NULL DEFAULT '',
			agenda       TEXT NOT NULL DEFAULT '',
			discussion   TEXT NOT NULL DEFAULT '',
			feedback     TEXT NOT NULL DEFAULT '',
			decisions    TEXT NOT NULL DEFAULT '',
			created_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS resources (
			id          INTEGER PRIMARY KEY AUTOINCREMENT,
			title       TEXT NOT NULL DEFAULT '',
			url         TEXT NOT NULL DEFAULT '',
			description TEXT NOT NULL DEFAULT '',
			category    TEXT NOT NULL DEFAULT 'Other',
			created_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS contact_messages (
			id         INTEGER PRIMARY KEY AUTOINCREMENT,
			name       TEXT NOT NULL DEFAULT '',
			email      TEXT NOT NULL DEFAULT '',
			message    TEXT NOT NULL DEFAULT '',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			return err
		}
	}
	return nil
}

// ──────────────────────────── Settings ────────────────────────────

func (db *DB) GetSetting(key string) (string, error) {
	var v string
	err := db.QueryRow("SELECT value FROM settings WHERE key=?", key).Scan(&v)
	return v, err
}

func (db *DB) SetSetting(key, value string) error {
	_, err := db.Exec(
		"INSERT INTO settings(key,value) VALUES(?,?) ON CONFLICT(key) DO UPDATE SET value=excluded.value",
		key, value,
	)
	return err
}

// ──────────────────────────── Notes ────────────────────────────

func scanNote(rows *sql.Rows) (Note, error) {
	var n Note
	return n, rows.Scan(&n.ID, &n.Title, &n.Content, &n.Tags, &n.Visibility, &n.CreatedAt, &n.UpdatedAt)
}

func (db *DB) ListNotes(search string) ([]Note, error) {
	q := "SELECT id,title,content,tags,visibility,created_at,updated_at FROM notes"
	var args []interface{}
	if search != "" {
		q += " WHERE title LIKE ? OR content LIKE ?"
		args = append(args, "%"+search+"%", "%"+search+"%")
	}
	q += " ORDER BY updated_at DESC"
	rows, err := db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Note
	for rows.Next() {
		n, err := scanNote(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, nil
}

func (db *DB) GetNote(id int64) (*Note, error) {
	rows, err := db.Query("SELECT id,title,content,tags,visibility,created_at,updated_at FROM notes WHERE id=?", id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	if !rows.Next() {
		return nil, sql.ErrNoRows
	}
	n, err := scanNote(rows)
	return &n, err
}

func (db *DB) CreateNote(title, content, tags, visibility string) (int64, error) {
	res, err := db.Exec("INSERT INTO notes(title,content,tags,visibility) VALUES(?,?,?,?)", title, content, tags, visibility)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (db *DB) UpdateNote(id int64, title, content, tags, visibility string) error {
	_, err := db.Exec(
		"UPDATE notes SET title=?,content=?,tags=?,visibility=?,updated_at=CURRENT_TIMESTAMP WHERE id=?",
		title, content, tags, visibility, id,
	)
	return err
}

func (db *DB) DeleteNote(id int64) error {
	_, err := db.Exec("DELETE FROM notes WHERE id=?", id)
	return err
}

func (db *DB) RecentNotes(n int) ([]Note, error) {
	rows, err := db.Query("SELECT id,title,content,tags,visibility,created_at,updated_at FROM notes ORDER BY updated_at DESC LIMIT ?", n)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Note
	for rows.Next() {
		note, err := scanNote(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, note)
	}
	return out, nil
}

// ──────────────────────────── Meetings ────────────────────────────

func scanMeeting(rows *sql.Rows) (Meeting, error) {
	var m Meeting
	return m, rows.Scan(&m.ID, &m.Title, &m.MeetingDate, &m.Agenda, &m.Discussion, &m.Feedback, &m.Decisions, &m.CreatedAt, &m.UpdatedAt)
}

func (db *DB) ListMeetings() ([]Meeting, error) {
	rows, err := db.Query(
		"SELECT id,title,meeting_date,agenda,discussion,feedback,decisions,created_at,updated_at FROM meetings ORDER BY meeting_date DESC, created_at DESC",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Meeting
	for rows.Next() {
		m, err := scanMeeting(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, nil
}

func (db *DB) GetMeeting(id int64) (*Meeting, error) {
	rows, err := db.Query(
		"SELECT id,title,meeting_date,agenda,discussion,feedback,decisions,created_at,updated_at FROM meetings WHERE id=?", id,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	if !rows.Next() {
		return nil, sql.ErrNoRows
	}
	m, err := scanMeeting(rows)
	return &m, err
}

func (db *DB) CreateMeeting(title, date, agenda, discussion, feedback, decisions string) (int64, error) {
	res, err := db.Exec(
		"INSERT INTO meetings(title,meeting_date,agenda,discussion,feedback,decisions) VALUES(?,?,?,?,?,?)",
		title, date, agenda, discussion, feedback, decisions,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (db *DB) UpdateMeeting(id int64, title, date, agenda, discussion, feedback, decisions string) error {
	_, err := db.Exec(
		"UPDATE meetings SET title=?,meeting_date=?,agenda=?,discussion=?,feedback=?,decisions=?,updated_at=CURRENT_TIMESTAMP WHERE id=?",
		title, date, agenda, discussion, feedback, decisions, id,
	)
	return err
}

func (db *DB) DeleteMeeting(id int64) error {
	_, err := db.Exec("DELETE FROM meetings WHERE id=?", id)
	return err
}

func (db *DB) RecentMeetings(n int) ([]Meeting, error) {
	rows, err := db.Query(
		"SELECT id,title,meeting_date,agenda,discussion,feedback,decisions,created_at,updated_at FROM meetings ORDER BY meeting_date DESC, created_at DESC LIMIT ?", n,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Meeting
	for rows.Next() {
		m, err := scanMeeting(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, nil
}

// ──────────────────────────── Resources ────────────────────────────

func scanResource(rows *sql.Rows) (Resource, error) {
	var r Resource
	return r, rows.Scan(&r.ID, &r.Title, &r.URL, &r.Description, &r.Category, &r.CreatedAt)
}

func (db *DB) ListResources() ([]Resource, error) {
	rows, err := db.Query(
		"SELECT id,title,url,description,category,created_at FROM resources ORDER BY category,title",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Resource
	for rows.Next() {
		r, err := scanResource(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, nil
}

func (db *DB) ListResourceGroups() ([]ResourceGroup, error) {
	resources, err := db.ListResources()
	if err != nil {
		return nil, err
	}
	var groups []ResourceGroup
	for _, r := range resources {
		if len(groups) == 0 || groups[len(groups)-1].Category != r.Category {
			groups = append(groups, ResourceGroup{Category: r.Category})
		}
		groups[len(groups)-1].Resources = append(groups[len(groups)-1].Resources, r)
	}
	return groups, nil
}

func (db *DB) GetResource(id int64) (*Resource, error) {
	rows, err := db.Query("SELECT id,title,url,description,category,created_at FROM resources WHERE id=?", id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	if !rows.Next() {
		return nil, sql.ErrNoRows
	}
	r, err := scanResource(rows)
	return &r, err
}

func (db *DB) CreateResource(title, url, description, category string) (int64, error) {
	res, err := db.Exec(
		"INSERT INTO resources(title,url,description,category) VALUES(?,?,?,?)",
		title, url, description, category,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (db *DB) UpdateResource(id int64, title, url, description, category string) error {
	_, err := db.Exec(
		"UPDATE resources SET title=?,url=?,description=?,category=? WHERE id=?",
		title, url, description, category, id,
	)
	return err
}

func (db *DB) DeleteResource(id int64) error {
	_, err := db.Exec("DELETE FROM resources WHERE id=?", id)
	return err
}

func (db *DB) RecentResources(n int) ([]Resource, error) {
	rows, err := db.Query(
		"SELECT id,title,url,description,category,created_at FROM resources ORDER BY created_at DESC LIMIT ?", n,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Resource
	for rows.Next() {
		r, err := scanResource(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, nil
}

// ──────────────────────────── Contact messages ────────────────────────────

func scanContactMessage(rows *sql.Rows) (ContactMessage, error) {
	var m ContactMessage
	return m, rows.Scan(&m.ID, &m.Name, &m.Email, &m.Message, &m.CreatedAt)
}

func (db *DB) CreateContactMessage(name, email, message string) (int64, error) {
	res, err := db.Exec(
		"INSERT INTO contact_messages(name,email,message) VALUES(?,?,?)",
		name, email, message,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (db *DB) ListContactMessages() ([]ContactMessage, error) {
	rows, err := db.Query(
		"SELECT id,name,email,message,created_at FROM contact_messages ORDER BY created_at DESC",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ContactMessage
	for rows.Next() {
		m, err := scanContactMessage(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, nil
}

func (db *DB) DeleteContactMessage(id int64) error {
	_, err := db.Exec("DELETE FROM contact_messages WHERE id=?", id)
	return err
}
