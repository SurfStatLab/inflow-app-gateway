package models

import "testing"

func TestAppInputValidateFlowAndFront(t *testing.T) {
	in := AppInput{
		Title:  "Leave",
		Slug:   "leave-request",
		Status: "",
		Auth:   AppAuth{Mode: AuthModeOpen},
		Routes: []Route{
			{
				Path: "",
				Kind: RouteKindFront,
				Front: &FrontTarget{
					Files: map[string]FrontFile{
						"index.html": {Body: "<html></html>"},
					},
				},
			},
			{
				Path: "submit",
				Kind: RouteKindFlow,
				Flow: &FlowTarget{FlowID: "flow_1"},
			},
		},
	}
	if err := in.Validate(); err != nil {
		t.Fatal(err)
	}
	if in.Status != StatusDraft {
		t.Fatalf("status: got %q", in.Status)
	}
	if in.Routes[1].Flow.ContextMode != ContextNew {
		t.Fatalf("context mode: got %q", in.Routes[1].Flow.ContextMode)
	}
	if in.Routes[1].Methods[0] != "POST" {
		t.Fatalf("method: got %v", in.Routes[1].Methods)
	}
}

func TestAppInputValidateRequiredAuth(t *testing.T) {
	in := AppInput{
		Title: "Secure",
		Auth:  AppAuth{Mode: AuthModeRequired, Method: AuthJWT, Secret: "pem-or-secret"},
		Routes: []Route{
			{Path: "run", Kind: RouteKindFlow, Flow: &FlowTarget{FlowID: "f1"}},
		},
	}
	if err := in.Validate(); err != nil {
		t.Fatal(err)
	}
	if in.Auth.HeaderKey != "Authorization" {
		t.Fatalf("header: %q", in.Auth.HeaderKey)
	}
}

func TestAppInputValidateRejectsOpenWithoutRoutes(t *testing.T) {
	in := AppInput{Title: "x"}
	if err := in.Validate(); err == nil {
		t.Fatal("expected error")
	}
}

func TestAppInputMigratesLegacyActions(t *testing.T) {
	in := AppInput{
		Title: "Legacy",
		Actions: []Action{
			{ID: "submit", Kind: "flow", Flow: &LegacyFlow{FlowID: "f1", ContextID: "c1"}},
		},
	}
	if err := in.Validate(); err != nil {
		t.Fatal(err)
	}
	if len(in.Routes) != 1 || in.Routes[0].Path != "submit" {
		t.Fatalf("routes: %+v", in.Routes)
	}
	if in.Routes[0].Flow.ContextMode != ContextExisting {
		t.Fatalf("expected existing context, got %q", in.Routes[0].Flow.ContextMode)
	}
}

func TestMatchFrontAndFlow(t *testing.T) {
	doc := AppDocument{
		Routes: []Route{
			{Path: "", Kind: RouteKindFront, Front: &FrontTarget{Entry: "index.html"}},
			{Path: "submit", Kind: RouteKindFlow, Methods: []string{"POST"}, Flow: &FlowTarget{FlowID: "f"}},
		},
	}
	if doc.MatchFlow("POST", "submit") == nil {
		t.Fatal("expected flow match")
	}
	front, rest := doc.MatchFront("app.js")
	if front == nil || rest != "app.js" {
		t.Fatalf("front=%v rest=%q", front, rest)
	}
}
