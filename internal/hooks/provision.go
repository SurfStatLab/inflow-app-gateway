package hooks

import (
	"context"
	"fmt"
	"strings"

	"github.com/Inflowenger/inflow-app-gateway/internal/flomorphic"
	"github.com/Inflowenger/inflow-app-gateway/internal/models"
)

// Provisioner binds each flow route to a FloMorphic webhook.
type Provisioner struct {
	Flo         *flomorphic.Client
	HookAllowIP []string
}

// Bind walks flow routes and creates or reuses the flow's webhook.
func (p *Provisioner) Bind(ctx context.Context, appTitle string, auth models.AppAuth, routes []models.Route) error {
	needsFlow := false
	for i := range routes {
		if routes[i].Kind == models.RouteKindFlow {
			needsFlow = true
			break
		}
	}
	if !needsFlow {
		return nil
	}
	if p == nil || p.Flo == nil || !p.Flo.Configured() {
		return fmt.Errorf("flomorphic is not configured (set FLOMORPHIC_URL) — flow URLs need a webhook")
	}

	for i := range routes {
		r := &routes[i]
		if r.Kind != models.RouteKindFlow || r.Flow == nil {
			continue
		}
		if err := p.bindOne(ctx, appTitle, auth, r); err != nil {
			return err
		}
	}
	return nil
}

func (p *Provisioner) bindOne(ctx context.Context, appTitle string, auth models.AppAuth, r *models.Route) error {
	existing, err := p.Flo.ListTriggers(ctx, r.Flow.FlowID)
	if err != nil {
		return fmt.Errorf("list triggers for flow %s: %w", r.Flow.FlowID, err)
	}

	var current *flomorphic.Trigger
	for i := range existing {
		t := existing[i]
		if t.Kind == "schedule" {
			return fmt.Errorf("flow %s already has a schedule trigger — clone the flow to expose it as an app URL", r.Flow.FlowID)
		}
		if t.Kind == "webhook" {
			cp := t
			current = &cp
		}
	}

	want := webhookFromApp(appTitle, auth, r, p.HookAllowIP)
	if current != nil {
		want.ID = current.ID
		want.Slug = current.Slug
		if r.Flow.WebhookID != "" && r.Flow.WebhookID != current.ID {
			return fmt.Errorf("flow %s webhook changed underneath this app", r.Flow.FlowID)
		}
	}

	saved, err := p.Flo.UpsertTrigger(ctx, want)
	if err != nil {
		return fmt.Errorf("save webhook for flow %s: %w", r.Flow.FlowID, err)
	}
	r.Flow.WebhookID = saved.ID
	r.Flow.WebhookSlug = saved.Slug
	r.Flow.WebhookURL = saved.URL
	return nil
}

func webhookFromApp(appTitle string, auth models.AppAuth, r *models.Route, allowIP []string) flomorphic.Trigger {
	title := strings.TrimSpace(r.Title)
	if title == "" {
		title = r.Path
	}
	if title == "" {
		title = "app"
	}
	t := flomorphic.Trigger{
		Kind:        "webhook",
		FlowID:      r.Flow.FlowID,
		StartNodeID: r.Flow.StartNodeID,
		Title:       appTitle + " · " + title,
		Enabled:     true,
		ContextMode: r.Flow.ContextMode,
		ContextID:   r.Flow.ContextID,
		Methods:     r.Methods,
	}
	if auth.Mode == models.AuthModeRequired {
		t.Auth = &flomorphic.WebhookAuth{
			Method:        auth.Method,
			HeaderKey:     auth.HeaderKey,
			HeaderPattern: auth.HeaderPattern,
			HashAlgo:      auth.HashAlgo,
			Digest:        auth.Digest,
			Secret:        auth.Secret,
		}
		return t
	}
	t.Auth = &flomorphic.WebhookAuth{Method: models.AuthNone}
	t.WhitelistIP = append([]string{}, allowIP...)
	return t
}
