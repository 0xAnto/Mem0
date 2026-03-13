package store

import (
	"crypto/sha256"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	_ "github.com/mattn/go-sqlite3"
)

var secretPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)sk-[a-zA-Z0-9]{32,}`),          // Generic secret key
	regexp.MustCompile(`(?i)AIza[0-9A-Za-z-_]{35}`),        // Google API Key
	regexp.MustCompile(`(?i)ghp_[a-zA-Z0-9]{36}`),          // GitHub PAT
	regexp.MustCompile(`(?i)ey[A-Za-z0-9-_]+\.ey[A-Za-z0-9-_]+\.[A-Za-z0-9-_]+`), // JWT
}

type Note struct {
	ID          int64    `json:"id"`
	Title       string   `json:"title"`
	Content     string   `json:"content"`
	Language    string   `json:"language"`
	Folder      string   `json:"folder"`
	ErrorType   string   `json:"error"`
	Fingerprint string   `json:"fingerprint"`
	CreatedAt   string   `json:"created_at"`
	Tags        []string `json:"tags"`
}

func (n *Note) CalcFP() string {
	if n.ErrorType == "" && n.Language == "" && n.Folder == "" {
		return ""
	}
	return fmt.Sprintf("%x", sha256.Sum256([]byte(strings.ToLower(n.ErrorType+n.Language+n.Folder))))
}

type Store struct {
	db *sql.DB
}

func New() (*Store, error) {
	home, _ := os.UserHomeDir()
	dbDir := filepath.Join(home, ".mem0")
	_ = os.MkdirAll(dbDir, 0755)
	db, err := sql.Open("sqlite3", filepath.Join(dbDir, "mem0.db"))
	if err != nil {
		return nil, err
	}

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS notes (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			title TEXT, content TEXT NOT NULL, language TEXT, folder TEXT, error TEXT, fingerprint TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		);
		CREATE TABLE IF NOT EXISTS tags (note_id INTEGER, tag TEXT);
	`)
	return &Store{db: db}, err
}

func (s *Store) Close() error { return s.db.Close() }

func Redact(content string) string {
	for _, p := range secretPatterns {
		content = p.ReplaceAllString(content, "[REDACTED]")
	}
	return content
}

func HasSecrets(content string) bool {
	for _, p := range secretPatterns {
		if p.MatchString(content) {
			return true
		}
	}
	return false
}

func (s *Store) Add(n Note) (int64, error) {
	if n.Fingerprint == "" {
		n.Fingerprint = n.CalcFP()
	}
	res, err := s.db.Exec("INSERT INTO notes (title, content, language, folder, error, fingerprint) VALUES (?, ?, ?, ?, ?, ?)",
		n.Title, n.Content, n.Language, n.Folder, n.ErrorType, n.Fingerprint)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	for _, t := range n.Tags {
		s.db.Exec("INSERT INTO tags (note_id, tag) VALUES (?, ?)", id, t)
	}
	return id, nil
}

func (s *Store) Search(query string, lang, folder, errType string) ([]Note, error) {
	q := "SELECT id, title, content, language, folder, error, created_at FROM notes WHERE (content LIKE ? OR title LIKE ? OR error LIKE ?)"
	args := []interface{}{"%" + query + "%", "%" + query + "%", "%" + query + "%"}
	if lang != "" { q += " AND language = ?"; args = append(args, lang) }
	if folder != "" { q += " AND folder = ?"; args = append(args, folder) }
	if errType != "" { q += " AND error = ?"; args = append(args, errType) }
	return s.query(q+" ORDER BY created_at DESC LIMIT 20", args...)
}

func (s *Store) List(limit int) ([]Note, error) {
	return s.query("SELECT id, title, content, language, folder, error, created_at FROM notes ORDER BY created_at DESC LIMIT ?", limit)
}

func (s *Store) Get(id int64) (*Note, error) {
	notes, err := s.query("SELECT id, title, content, language, folder, error, created_at FROM notes WHERE id = ?", id)
	if err != nil || len(notes) == 0 { return nil, err }
	return &notes[0], nil
}

func (s *Store) GetByFingerprint(fp string) (*Note, error) {
	if fp == "" { return nil, nil }
	notes, err := s.query("SELECT id, title, content, language, folder, error, created_at FROM notes WHERE fingerprint = ? ORDER BY created_at DESC LIMIT 1", fp)
	if err != nil || len(notes) == 0 { return nil, err }
	return &notes[0], nil
}

func (s *Store) query(q string, args ...interface{}) ([]Note, error) {
	rows, err := s.db.Query(q, args...)
	if err != nil { return nil, err }
	defer rows.Close()
	var notes []Note
	for rows.Next() {
		var n Note
		var title, lang, folder, errType sql.NullString
		if err := rows.Scan(&n.ID, &title, &n.Content, &lang, &folder, &errType, &n.CreatedAt); err != nil { return nil, err }
		n.Title, n.Language, n.Folder, n.ErrorType = title.String, lang.String, folder.String, errType.String
		tRows, _ := s.db.Query("SELECT tag FROM tags WHERE note_id = ?", n.ID)
		for tRows != nil && tRows.Next() {
			var t string
			tRows.Scan(&t)
			n.Tags = append(n.Tags, t)
		}
		if tRows != nil { tRows.Close() }
		notes = append(notes, n)
	}
	return notes, nil
}
