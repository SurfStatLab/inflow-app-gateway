package store

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/Inflowenger/inflow-app-gateway/internal/models"
)

func TestCreateGetUpdateDelete(t *testing.T) {
	dir := t.TempDir()
	st, err := Open(filepath.Join(dir, "apps.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	ctx := context.Background()
	doc, err := st.Create(ctx, models.AppInput{
		Title:  "Leave",
		Slug:   "leave",
		Status: models.StatusDraft,
		Form:   models.Form{JSONSchema: `{"type":"object"}`},
		Actions: []models.Action{
			{ID: "ping", Kind: models.ActionKindHTTP, HTTP: &models.HTTPTarget{Method: "GET", URL: "https://example.com"}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if doc.ID == "" {
		t.Fatal("expected minted id")
	}

	got, err := st.Get(ctx, doc.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "Leave" {
		t.Fatalf("title %q", got.Title)
	}

	updated, err := st.Update(ctx, doc.ID, models.AppInput{
		Title:  "Leave v2",
		Slug:   "leave",
		Status: models.StatusPublished,
		Form:   models.Form{},
		Actions: []models.Action{},
	})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Title != "Leave v2" || updated.Status != models.StatusPublished {
		t.Fatalf("unexpected update: %+v", updated)
	}

	list, err := st.List(ctx)
	if err != nil || len(list) != 1 {
		t.Fatalf("list: %v len=%d", err, len(list))
	}

	if err := st.Delete(ctx, doc.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := st.Get(ctx, doc.ID); err != ErrNotFound {
		t.Fatalf("expected not found, got %v", err)
	}
}
