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
		Auth:   models.AppAuth{Mode: models.AuthModeOpen, Method: models.AuthNone},
		Routes: []models.Route{
			{Path: "submit", Kind: models.RouteKindFlow, Methods: []string{"POST"}, Flow: &models.FlowTarget{FlowID: "f1", ContextMode: models.ContextNew}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if doc.ID == "" {
		t.Fatal("expected minted id")
	}

	got, err := st.GetByKey(ctx, "leave")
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
		Auth:   models.AppAuth{Mode: models.AuthModeOpen, Method: models.AuthNone},
		Routes: []models.Route{},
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
