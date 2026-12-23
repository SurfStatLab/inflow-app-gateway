package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	_ "modernc.org/sqlite"

	"github.com/Inflowenger/inflow-app-gateway/internal/models"
)

// ErrNotFound is returned when an app id does not exist.
var ErrNotFound = errors.New("app not found")

// ErrSlugTaken is returned when a slug is already used by another app.
var ErrSlugTaken = errors.New("slug already in use")

// Store persists AppDocuments in SQLite.
type Store struct {
	db *sql.DB
}

// Open creates the parent directory if needed, opens SQLite, and migrates.
func Open(path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil && filepath.Dir(path) != "." {
		return nil, fmt.Errorf("mkdir database dir: %w", err)
	}
	db, err := sql.Open("sqlite", path+"?_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) migrate() error {
	_, err := s.db.Exec(`
CREATE TABLE IF NOT EXISTS apps (
  id TEXT PRIMARY KEY,
  slug TEXT NOT NULL DEFAULT '',
  title TEXT NOT NULL,
  status TEXT NOT NULL,
  form_json TEXT NOT NULL,
  actions_json TEXT NOT NULL,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS apps_slug_idx ON apps(slug);
`)
	if err != nil {
		return err
	}
	if err := s.addColumn("auth_json", `TEXT NOT NULL DEFAULT '{}'`); err != nil {
		return err
	}
	return s.addColumn("routes_json", `TEXT NOT NULL DEFAULT '[]'`)
}

func (s *Store) addColumn(name, decl string) error {
	_, err := s.db.Exec(`ALTER TABLE apps ADD COLUMN ` + name + ` ` + decl)
	if err != nil && !strings.Contains(strings.ToLower(err.Error()), "duplicate column") {
		return err
	}
	return nil
}

// Create inserts a new app and returns the minted document.
func (s *Store) Create(ctx context.Context, in models.AppInput) (*models.AppDocument, error) {
	if err := s.ensureSlugFree(ctx, in.Slug, ""); err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	doc := &models.AppDocument{
		ID:        uuid.NewString(),
		Slug:      in.Slug,
		Title:     in.Title,
		Status:    in.Status,
		Auth:      in.Auth,
		Routes:    in.Routes,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.insert(ctx, doc); err != nil {
		return nil, err
	}
	doc.Hydrate()
	return doc, nil
}

func (s *Store) insert(ctx context.Context, doc *models.AppDocument) error {
	authJSON, routesJSON, err := marshalParts(doc)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `
INSERT INTO apps (id, slug, title, status, form_json, actions_json, auth_json, routes_json, created_at, updated_at)
VALUES (?, ?, ?, ?, '{}', '[]', ?, ?, ?, ?)`,
		doc.ID, doc.Slug, doc.Title, doc.Status,
		authJSON, routesJSON,
		doc.CreatedAt.Format(time.RFC3339Nano),
		doc.UpdatedAt.Format(time.RFC3339Nano),
	)
	return err
}

// List returns all apps, newest first.
func (s *Store) List(ctx context.Context) ([]models.AppDocument, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT id, slug, title, status, form_json, actions_json, auth_json, routes_json, created_at, updated_at
FROM apps ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]models.AppDocument, 0)
	for rows.Next() {
		doc, err := scanApp(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *doc)
	}
	return out, rows.Err()
}

// Get returns one app by id.
func (s *Store) Get(ctx context.Context, id string) (*models.AppDocument, error) {
	row := s.db.QueryRowContext(ctx, `
SELECT id, slug, title, status, form_json, actions_json, auth_json, routes_json, created_at, updated_at
FROM apps WHERE id = ?`, id)
	doc, err := scanApp(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return doc, err
}

// GetByKey resolves an app by minted id or slug.
func (s *Store) GetByKey(ctx context.Context, key string) (*models.AppDocument, error) {
	key = strings.TrimSpace(key)
	if key == "" {
		return nil, ErrNotFound
	}
	if doc, err := s.Get(ctx, key); err == nil {
		return doc, nil
	} else if !errors.Is(err, ErrNotFound) {
		return nil, err
	}
	row := s.db.QueryRowContext(ctx, `
SELECT id, slug, title, status, form_json, actions_json, auth_json, routes_json, created_at, updated_at
FROM apps WHERE slug = ? AND slug != ''`, key)
	doc, err := scanApp(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return doc, err
}

// Update replaces an existing app's mutable fields.
func (s *Store) Update(ctx context.Context, id string, in models.AppInput) (*models.AppDocument, error) {
	existing, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := s.ensureSlugFree(ctx, in.Slug, id); err != nil {
		return nil, err
	}
	if in.Auth.Secret == "" && existing.Auth.Secret != "" {
		in.Auth.Secret = existing.Auth.Secret
		in.Auth.HasSecret = true
	}
	now := time.Now().UTC()
	doc := &models.AppDocument{
		ID:        existing.ID,
		Slug:      in.Slug,
		Title:     in.Title,
		Status:    in.Status,
		Auth:      in.Auth,
		Routes:    in.Routes,
		CreatedAt: existing.CreatedAt,
		UpdatedAt: now,
	}
	authJSON, routesJSON, err := marshalParts(doc)
	if err != nil {
		return nil, err
	}
	res, err := s.db.ExecContext(ctx, `
UPDATE apps SET slug=?, title=?, status=?, form_json='{}', actions_json='[]', auth_json=?, routes_json=?, updated_at=?
WHERE id=?`,
		doc.Slug, doc.Title, doc.Status,
		authJSON, routesJSON,
		doc.UpdatedAt.Format(time.RFC3339Nano),
		doc.ID,
	)
	if err != nil {
		return nil, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return nil, ErrNotFound
	}
	doc.Hydrate()
	return doc, nil
}

// Delete removes an app by id.
func (s *Store) Delete(ctx context.Context, id string) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM apps WHERE id = ?`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) ensureSlugFree(ctx context.Context, slug, exceptID string) error {
	slug = strings.TrimSpace(slug)
	if slug == "" {
		return nil
	}
	var id string
	err := s.db.QueryRowContext(ctx, `SELECT id FROM apps WHERE slug = ?`, slug).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if exceptID != "" && id == exceptID {
		return nil
	}
	return ErrSlugTaken
}

func marshalParts(doc *models.AppDocument) (authJSON, routesJSON string, err error) {
	a, err := json.Marshal(doc.Auth)
	if err != nil {
		return "", "", err
	}
	r, err := json.Marshal(doc.Routes)
	if err != nil {
		return "", "", err
	}
	return string(a), string(r), nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanApp(row rowScanner) (*models.AppDocument, error) {
	var (
		doc                                                         models.AppDocument
		formJSON, actionsJSON, authJSON, routesJSON, createdAt, updatedAt string
	)
	if err := row.Scan(
		&doc.ID, &doc.Slug, &doc.Title, &doc.Status,
		&formJSON, &actionsJSON, &authJSON, &routesJSON, &createdAt, &updatedAt,
	); err != nil {
		return nil, err
	}
	if formJSON != "" && formJSON != "{}" {
		if err := json.Unmarshal([]byte(formJSON), &doc.Form); err != nil {
			return nil, fmt.Errorf("decode form: %w", err)
		}
	}
	if actionsJSON != "" && actionsJSON != "[]" {
		if err := json.Unmarshal([]byte(actionsJSON), &doc.Actions); err != nil {
			return nil, fmt.Errorf("decode actions: %w", err)
		}
	}
	if authJSON != "" && authJSON != "{}" {
		if err := json.Unmarshal([]byte(authJSON), &doc.Auth); err != nil {
			return nil, fmt.Errorf("decode auth: %w", err)
		}
	}
	if routesJSON != "" && routesJSON != "[]" {
		if err := json.Unmarshal([]byte(routesJSON), &doc.Routes); err != nil {
			return nil, fmt.Errorf("decode routes: %w", err)
		}
	}
	var err error
	doc.CreatedAt, err = parseTime(createdAt)
	if err != nil {
		return nil, err
	}
	doc.UpdatedAt, err = parseTime(updatedAt)
	if err != nil {
		return nil, err
	}
	doc.Hydrate()
	return &doc, nil
}

func parseTime(s string) (time.Time, error) {
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		return time.Parse(time.RFC3339, s)
	}
	return t, nil
}
