package models

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// Status values for an app definition.
const (
	StatusDraft     = "draft"
	StatusPublished = "published"
)

// Action kinds.
const (
	ActionKindFlow = "flow"
	ActionKindHTTP = "http"
)

// AppDocument is the wire contract for a registered app.
type AppDocument struct {
	ID        string    `json:"id"`
	Slug      string    `json:"slug,omitempty"`
	Title     string    `json:"title"`
	Status    string    `json:"status"`
	Form      Form      `json:"form"`
	Actions   []Action  `json:"actions"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// Form mirrors the inflow-js @form renderer contract.
type Form struct {
	JSONSchema string    `json:"jsonschema,omitempty"`
	JSONUI     string    `json:"jsonui,omitempty"`
	Renderer   *Renderer `json:"renderer,omitempty"`
}

// Renderer is a remote/sandbox guest definition.
type Renderer struct {
	Type       string `json:"type"`                 // "jsonforms" | "remote" | "iframe"
	Module     string `json:"module,omitempty"`     // URL of ES module
	Code       string `json:"code,omitempty"`       // inline ES module source
	Integrity  string `json:"integrity,omitempty"`  // optional sha384-…
	Framework  string `json:"framework,omitempty"`  // vue | react | js
	Height     string `json:"height,omitempty"`
	Timeout    int    `json:"timeout,omitempty"`
}

// Action is a named backend binding exposed to the guest.
type Action struct {
	ID    string       `json:"id"`
	Title string       `json:"title,omitempty"`
	Kind  string       `json:"kind"` // flow | http
	Flow  *FlowTarget  `json:"flow,omitempty"`
	HTTP  *HTTPTarget  `json:"http,omitempty"`
}

// FlowTarget binds an action to FloMorphic POST /process.
type FlowTarget struct {
	FlowID    string `json:"flowId"`
	ContextID string `json:"contextId"`
}

// HTTPTarget binds an action to an outbound HTTP call.
type HTTPTarget struct {
	Method  string            `json:"method"`
	URL     string            `json:"url"`
	Headers map[string]string `json:"headers,omitempty"`
}

// AppInput is the create/update body (id is server-minted on create).
type AppInput struct {
	Slug    string   `json:"slug"`
	Title   string   `json:"title"`
	Status  string   `json:"status"`
	Form    Form     `json:"form"`
	Actions []Action `json:"actions"`
}

// ActionInvokeBody is the guest payload for POST .../actions/:actionId.
type ActionInvokeBody struct {
	Entry   map[string]any `json:"entry"`
	Body    json.RawMessage `json:"body"`
	Headers map[string]string `json:"headers"`
}

// Validate checks create/update constraints.
func (in *AppInput) Validate() error {
	if strings.TrimSpace(in.Title) == "" {
		return fmt.Errorf("title is required")
	}
	status := strings.TrimSpace(in.Status)
	if status == "" {
		in.Status = StatusDraft
	} else if status != StatusDraft && status != StatusPublished {
		return fmt.Errorf("status must be %q or %q", StatusDraft, StatusPublished)
	} else {
		in.Status = status
	}

	if in.Form.Renderer != nil {
		r := in.Form.Renderer
		if r.Type == "" {
			r.Type = "remote"
		}
		if r.Code != "" && !looksLikeESModule(r.Code) {
			return fmt.Errorf("renderer.code must be an ES module (export default …)")
		}
		if r.Code == "" && strings.TrimSpace(r.Module) == "" && r.Type == "remote" {
			return fmt.Errorf("renderer.remote requires code or module")
		}
		fw := strings.ToLower(strings.TrimSpace(r.Framework))
		if fw != "" && fw != "vue" && fw != "react" && fw != "js" && fw != "preact" {
			return fmt.Errorf("renderer.framework must be vue, react, js, or preact")
		}
	}

	seen := map[string]struct{}{}
	for i := range in.Actions {
		a := &in.Actions[i]
		id := strings.TrimSpace(a.ID)
		if id == "" {
			return fmt.Errorf("actions[%d].id is required", i)
		}
		a.ID = id
		if _, ok := seen[id]; ok {
			return fmt.Errorf("duplicate action id %q", id)
		}
		seen[id] = struct{}{}

		kind := strings.ToLower(strings.TrimSpace(a.Kind))
		switch kind {
		case ActionKindFlow:
			a.Kind = ActionKindFlow
			if a.Flow == nil || strings.TrimSpace(a.Flow.FlowID) == "" {
				return fmt.Errorf("action %q: flow.flowId is required", id)
			}
			if strings.TrimSpace(a.Flow.ContextID) == "" {
				return fmt.Errorf("action %q: flow.contextId is required", id)
			}
			a.HTTP = nil
		case ActionKindHTTP:
			a.Kind = ActionKindHTTP
			if a.HTTP == nil || strings.TrimSpace(a.HTTP.URL) == "" {
				return fmt.Errorf("action %q: http.url is required", id)
			}
			method := strings.ToUpper(strings.TrimSpace(a.HTTP.Method))
			if method == "" {
				method = "POST"
			}
			a.HTTP.Method = method
			a.Flow = nil
		default:
			return fmt.Errorf("action %q: kind must be %q or %q", id, ActionKindFlow, ActionKindHTTP)
		}
	}
	if in.Actions == nil {
		in.Actions = []Action{}
	}
	return nil
}

func looksLikeESModule(code string) bool {
	c := strings.TrimSpace(code)
	return strings.Contains(c, "export default") || strings.Contains(c, "export{") || strings.Contains(c, "export {")
}
