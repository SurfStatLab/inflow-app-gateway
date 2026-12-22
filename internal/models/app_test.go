package models

import "testing"

func TestAppInputValidate(t *testing.T) {
	in := AppInput{
		Title:  "Demo",
		Status: "",
		Form: Form{
			Renderer: &Renderer{
				Type: "remote",
				Code: "export default async function guest() { return {}; }",
			},
		},
		Actions: []Action{
			{ID: "submit", Kind: "http", HTTP: &HTTPTarget{URL: "https://example.com"}},
		},
	}
	if err := in.Validate(); err != nil {
		t.Fatal(err)
	}
	if in.Status != StatusDraft {
		t.Fatalf("status: got %q", in.Status)
	}
	if in.Actions[0].HTTP.Method != "POST" {
		t.Fatalf("method: got %q", in.Actions[0].HTTP.Method)
	}
}

func TestAppInputValidateRejectsBadRenderer(t *testing.T) {
	in := AppInput{
		Title: "x",
		Form: Form{
			Renderer: &Renderer{Type: "remote", Code: "function nope() {}"},
		},
	}
	if err := in.Validate(); err == nil {
		t.Fatal("expected error")
	}
}

func TestAppInputValidateDuplicateAction(t *testing.T) {
	in := AppInput{
		Title: "x",
		Actions: []Action{
			{ID: "a", Kind: "http", HTTP: &HTTPTarget{URL: "https://example.com"}},
			{ID: "a", Kind: "http", HTTP: &HTTPTarget{URL: "https://example.com"}},
		},
	}
	if err := in.Validate(); err == nil {
		t.Fatal("expected duplicate error")
	}
}
