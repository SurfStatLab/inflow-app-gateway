package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/google/uuid"
	_ "modernc.org/sqlite"

	"github.com/Inflowenger/inflow-app-gateway/internal/models"
)

// ErrNotFound is returned when an app id does not exist.
var ErrNotFound = errors.New("app not found")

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
	return err
}

// Create inserts a new app and returns the minted document.
func (s *Store) Create(ctx context.Context, in models.AppInput) (*models.AppDocument, error) {
	now := time.Now().UTC()
	doc := &models.AppDocument{
		ID:        uuid.NewString(),
		Slug:      in.Slug,
		Title:     in.Title,
		Status:    in.Status,
		Form:      in.Form,
		Actions:   in.Actions,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.insert(ctx, doc); err != nil {
		return nil, err
	}
	return doc, nil
}

func (s *Store) insert(ctx context.Context, doc *models.AppDocument) error {
	formJSON, err := json.Marshal(doc.Form)
	if err != nil {
		return err
	}
	actionsJSON, err := json.Marshal(doc.Actions)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `
INSERT INTO apps (id, slug, title, status, form_json, actions_json, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		doc.ID, doc.Slug, doc.Title, doc.Status,
		string(formJSON), string(actionsJSON),
		doc.CreatedAt.Format(time.RFC3339Nano),
		doc.UpdatedAt.Format(time.RFC3339Nano),
	)
	return err
}

// List returns all apps, newest first.
func (s *Store) List(ctx context.Context) ([]models.AppDocument, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT id, slug, title, status, form_json, actions_json, created_at, updated_at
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
SELECT id, slug, title, status, form_json, actions_json, created_at, updated_at
FROM apps WHERE id = ?`, id)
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
	now := time.Now().UTC()
	doc := &models.AppDocument{
		ID:        existing.ID,
		Slug:      in.Slug,
		Title:     in.Title,
		Status:    in.Status,
		Form:      in.Form,
		Actions:   in.Actions,
		CreatedAt: existing.CreatedAt,
		UpdatedAt: now,
	}
	formJSON, err := json.Marshal(doc.Form)
	if err != nil {
		return nil, err
	}
	actionsJSON, err := json.Marshal(doc.Actions)
	if err != nil {
		return nil, err
	}
	res, err := s.db.ExecContext(ctx, `
UPDATE apps SET slug=?, title=?, status=?, form_json=?, actions_json=?, updated_at=?
WHERE id=?`,
		doc.Slug, doc.Title, doc.Status,
		string(formJSON), string(actionsJSON),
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

type rowScanner interface {
	Scan(dest ...any) error
}

func scanApp(row rowScanner) (*models.AppDocument, error) {
	var (
		doc                                          models.AppDocument
		formJSON, actionsJSON, createdAt, updatedAt string
	)
	if err := row.Scan(
		&doc.ID, &doc.Slug, &doc.Title, &doc.Status,
		&formJSON, &actionsJSON, &createdAt, &updatedAt,
	); err != nil {
		return nil, err
	}
	if err := json.Unmarshal([]byte(formJSON), &doc.Form); err != nil {
		return nil, fmt.Errorf("decode form: %w", err)
	}
	if err := json.Unmarshal([]byte(actionsJSON), &doc.Actions); err != nil {
		return nil, fmt.Errorf("decode actions: %w", err)
	}
	if doc.Actions == nil {
		doc.Actions = []models.Action{}
	}
	var err error
	doc.CreatedAt, err = time.Parse(time.RFC3339Nano, createdAt)
	if err != nil {
		doc.CreatedAt, err = time.Parse(time.RFC3339, createdAt)
		if err != nil {
			return nil, err
		}
	}
	doc.UpdatedAt, err = time.Parse(time.RFC3339Nano, updatedAt)
	if err != nil {
		doc.UpdatedAt, err = time.Parse(time.RFC3339, updatedAt)
		if err != nil {
			return nil, err
		}
	}
	return &doc, nil
}
