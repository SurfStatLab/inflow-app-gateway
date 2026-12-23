package models

import (
	"fmt"
	"mime"
	"path"
	"regexp"
	"strings"
	"time"
)

// Status values for an app definition.
const (
	StatusDraft     = "draft"
	StatusPublished = "published"
)

// Auth modes for an app. Open apps accept calls with no credential; required
// apps delegate verification to the FloMorphic webhook bound to each flow URL.
const (
	AuthModeOpen     = "open"
	AuthModeRequired = "required"
)

// Webhook auth methods — the same set FloMorphic uses on /hooks/:slug.
const (
	AuthNone   = "none"
	AuthStatic = "static"
	AuthBasic  = "basic"
	AuthJWT    = "jwt"
	AuthHMAC   = "hmac"
)

// Route kinds. Flow routes map a short URL to a process; front routes serve
// the HTML/JS a browser, embed, or client-side app loads with GET.
const (
	RouteKindFlow  = "flow"
	RouteKindFront = "front"
)

const (
	ContextNew      = "new"
	ContextExisting = "existing"
)

const maxFrontBytes = 2 << 20

var slugRE = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
var pathRE = regexp.MustCompile(`^[a-zA-Z0-9._~/-]*$`)

// AppDocument is the wire contract for a registered app.
type AppDocument struct {
	ID         string    `json:"id"`
	Slug       string    `json:"slug,omitempty"`
	Title      string    `json:"title"`
	Status     string    `json:"status"`
	Auth       AppAuth   `json:"auth"`
	Routes     []Route   `json:"routes"`
	PublicPath string    `json:"publicPath,omitempty"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`

	// Legacy fields kept so older rows still decode. New writes leave them empty.
	Form    Form     `json:"form,omitempty"`
	Actions []Action `json:"actions,omitempty"`
}

// AppAuth is the app-level access policy. Secrets are write-only.
type AppAuth struct {
	Mode          string `json:"mode"`
	Method        string `json:"method,omitempty"`
	HeaderKey     string `json:"headerKey,omitempty"`
	HeaderPattern string `json:"headerPattern,omitempty"`
	HashAlgo      string `json:"hashAlgo,omitempty"`
	Digest        string `json:"digest,omitempty"`
	Secret        string `json:"secret,omitempty"`
	HasSecret     bool   `json:"hasSecret,omitempty"`
}

// Route is one short URL on the app: a flow mapping or a GET front surface.
type Route struct {
	Path       string       `json:"path"`
	Methods    []string     `json:"methods"`
	Kind       string       `json:"kind"`
	Title      string       `json:"title,omitempty"`
	Flow       *FlowTarget  `json:"flow,omitempty"`
	Front      *FrontTarget `json:"front,omitempty"`
	PublicPath string       `json:"publicPath,omitempty"`
}

// FlowTarget binds a short URL to a FloMorphic flow. The gateway provisions
// (or reuses) a webhook on that flow and proxies the public URL to /hooks/:slug.
type FlowTarget struct {
	FlowID      string `json:"flowId"`
	ContextMode string `json:"contextMode,omitempty"`
	ContextID   string `json:"contextId,omitempty"`
	StartNodeID string `json:"startNodeId,omitempty"`
	WebhookID   string `json:"webhookId,omitempty"`
	WebhookSlug string `json:"webhookSlug,omitempty"`
	WebhookURL  string `json:"webhookUrl,omitempty"`
}

// FrontTarget is the GET surface: hosted files or a remote module/SPA URL.
type FrontTarget struct {
	Entry  string               `json:"entry,omitempty"`
	Files  map[string]FrontFile `json:"files,omitempty"`
	Module string               `json:"module,omitempty"`
}

// FrontFile is one hosted asset.
type FrontFile struct {
	ContentType string `json:"contentType,omitempty"`
	Body        string `json:"body"`
}

// Form is the retired renderer contract, kept for decoding old rows.
type Form struct {
	JSONSchema string    `json:"jsonschema,omitempty"`
	JSONUI     string    `json:"jsonui,omitempty"`
	Renderer   *Renderer `json:"renderer,omitempty"`
}

// Renderer is the retired guest-module contract.
type Renderer struct {
	Type      string `json:"type"`
	Module    string `json:"module,omitempty"`
	Code      string `json:"code,omitempty"`
	Integrity string `json:"integrity,omitempty"`
	Framework string `json:"framework,omitempty"`
	Height    string `json:"height,omitempty"`
	Timeout   int    `json:"timeout,omitempty"`
}

// Action is the retired named-action contract.
type Action struct {
	ID    string      `json:"id"`
	Title string      `json:"title,omitempty"`
	Kind  string      `json:"kind"`
	Flow  *LegacyFlow `json:"flow,omitempty"`
	HTTP  *HTTPTarget `json:"http,omitempty"`
}

// LegacyFlow is the old POST /process binding.
type LegacyFlow struct {
	FlowID    string `json:"flowId"`
	ContextID string `json:"contextId"`
}

// HTTPTarget is the old outbound HTTP action.
type HTTPTarget struct {
	Method  string            `json:"method"`
	URL     string            `json:"url"`
	Headers map[string]string `json:"headers,omitempty"`
}

// AppInput is the create/update body (id is server-minted on create).
type AppInput struct {
	Slug   string  `json:"slug"`
	Title  string  `json:"title"`
	Status string  `json:"status"`
	Auth   AppAuth `json:"auth"`
	Routes []Route `json:"routes"`

	Form    Form     `json:"form,omitempty"`
	Actions []Action `json:"actions,omitempty"`
}

// AppKey is the public path key: slug when set, otherwise the minted id.
func (d *AppDocument) AppKey() string {
	if s := strings.TrimSpace(d.Slug); s != "" {
		return s
	}
	return d.ID
}

// Redact clears write-only secrets before a document is returned.
func (d *AppDocument) Redact() {
	d.Auth.HasSecret = d.Auth.Secret != "" || d.Auth.HasSecret
	d.Auth.Secret = ""
}

// FillPublic stamps public paths onto the document and its routes.
func (d *AppDocument) FillPublic() {
	key := d.AppKey()
	d.PublicPath = "/a/" + key
	for i := range d.Routes {
		p := strings.Trim(d.Routes[i].Path, "/")
		if p == "" {
			d.Routes[i].PublicPath = d.PublicPath + "/"
		} else {
			d.Routes[i].PublicPath = d.PublicPath + "/" + p
		}
	}
}

// Validate checks create/update constraints and normalizes defaults.
func (in *AppInput) Validate() error {
	in.Title = strings.TrimSpace(in.Title)
	if in.Title == "" {
		return fmt.Errorf("title is required")
	}
	in.Slug = strings.Trim(strings.ToLower(strings.TrimSpace(in.Slug)), "/")
	if in.Slug != "" && !slugRE.MatchString(in.Slug) {
		return fmt.Errorf("slug must be lowercase letters, digits, and hyphens")
	}

	status := strings.TrimSpace(in.Status)
	if status == "" {
		in.Status = StatusDraft
	} else if status != StatusDraft && status != StatusPublished {
		return fmt.Errorf("status must be %q or %q", StatusDraft, StatusPublished)
	} else {
		in.Status = status
	}

	if err := in.Auth.normalize(); err != nil {
		return err
	}

	if len(in.Routes) == 0 {
		in.migrateLegacy()
	}
	if in.Routes == nil {
		in.Routes = []Route{}
	}
	if len(in.Routes) == 0 {
		return fmt.Errorf("an app needs at least one route (a flow URL or a GET front)")
	}

	seen := map[string]struct{}{}
	frontBytes := 0
	flowIDs := map[string]string{}
	for i := range in.Routes {
		r := &in.Routes[i]
		if err := r.normalize(); err != nil {
			return fmt.Errorf("routes[%d]: %w", i, err)
		}
		key := r.Kind + " " + strings.Join(r.Methods, ",") + " /" + r.Path
		if _, ok := seen[key]; ok {
			return fmt.Errorf("duplicate route %s", key)
		}
		seen[key] = struct{}{}

		if r.Kind == RouteKindFlow {
			if other, ok := flowIDs[r.Flow.FlowID]; ok && other != r.Path {
				return fmt.Errorf("flow %q is already mapped on this app at /%s — a FloMorphic flow can have only one webhook", r.Flow.FlowID, other)
			}
			flowIDs[r.Flow.FlowID] = r.Path
		}
		if r.Kind == RouteKindFront && r.Front != nil {
			for _, f := range r.Front.Files {
				frontBytes += len(f.Body)
			}
		}
	}
	if frontBytes > maxFrontBytes {
		return fmt.Errorf("front files exceed %d bytes", maxFrontBytes)
	}

	in.Form = Form{}
	in.Actions = []Action{}
	return nil
}

func (a *AppAuth) normalize() error {
	mode := strings.ToLower(strings.TrimSpace(a.Mode))
	if mode == "" {
		mode = AuthModeOpen
	}
	if mode != AuthModeOpen && mode != AuthModeRequired {
		return fmt.Errorf("auth.mode must be %q or %q", AuthModeOpen, AuthModeRequired)
	}
	a.Mode = mode

	if mode == AuthModeOpen {
		a.Method = AuthNone
		a.HeaderKey = ""
		a.HeaderPattern = ""
		a.HashAlgo = ""
		a.Digest = ""
		a.Secret = ""
		return nil
	}

	method := strings.ToLower(strings.TrimSpace(a.Method))
	switch method {
	case AuthStatic, AuthBasic, AuthJWT, AuthHMAC:
		a.Method = method
	default:
		return fmt.Errorf("auth.method must be static, basic, jwt, or hmac when auth is required")
	}
	a.HeaderKey = strings.TrimSpace(a.HeaderKey)
	if a.HeaderKey == "" {
		if method == AuthHMAC {
			a.HeaderKey = "X-Signature"
		} else {
			a.HeaderKey = "Authorization"
		}
	}
	a.HeaderPattern = strings.TrimSpace(a.HeaderPattern)
	if method == AuthJWT && a.HeaderPattern == "" {
		a.HeaderPattern = `^Bearer (.+)$`
	}
	if method == AuthHMAC {
		algo := strings.ToLower(strings.TrimSpace(a.HashAlgo))
		if algo == "" {
			algo = "sha256"
		}
		if algo != "sha256" && algo != "sha384" && algo != "sha512" {
			return fmt.Errorf("auth.hashAlgo must be sha256, sha384, or sha512")
		}
		a.HashAlgo = algo
		digest := strings.ToLower(strings.TrimSpace(a.Digest))
		if digest == "" {
			digest = "hex"
		}
		if digest != "hex" && digest != "base64" {
			return fmt.Errorf("auth.digest must be hex or base64")
		}
		a.Digest = digest
	}
	return nil
}

func (r *Route) normalize() error {
	r.Path = strings.Trim(strings.TrimSpace(r.Path), "/")
	if r.Path != "" && (!pathRE.MatchString(r.Path) || strings.Contains(r.Path, "..")) {
		return fmt.Errorf("path %q is not a safe short URL", r.Path)
	}
	r.Title = strings.TrimSpace(r.Title)
	kind := strings.ToLower(strings.TrimSpace(r.Kind))
	switch kind {
	case RouteKindFlow:
		r.Kind = RouteKindFlow
		r.Front = nil
		if r.Flow == nil || strings.TrimSpace(r.Flow.FlowID) == "" {
			return fmt.Errorf("flow.flowId is required")
		}
		r.Flow.FlowID = strings.TrimSpace(r.Flow.FlowID)
		mode := strings.ToLower(strings.TrimSpace(r.Flow.ContextMode))
		if mode == "" {
			mode = ContextNew
		}
		if mode != ContextNew && mode != ContextExisting {
			return fmt.Errorf("flow.contextMode must be %q or %q", ContextNew, ContextExisting)
		}
		r.Flow.ContextMode = mode
		r.Flow.ContextID = strings.TrimSpace(r.Flow.ContextID)
		if mode == ContextExisting && r.Flow.ContextID == "" {
			return fmt.Errorf("flow.contextId is required when contextMode is existing")
		}
		if mode == ContextNew {
			r.Flow.ContextID = ""
		}
		r.Flow.StartNodeID = strings.TrimSpace(r.Flow.StartNodeID)
		if len(r.Methods) == 0 {
			r.Methods = []string{"POST"}
		}
		r.Methods = normalizeMethods(r.Methods)
		if r.Title == "" {
			r.Title = r.Path
			if r.Title == "" {
				r.Title = "flow"
			}
		}
	case RouteKindFront:
		r.Kind = RouteKindFront
		r.Flow = nil
		r.Methods = []string{"GET"}
		if r.Front == nil {
			return fmt.Errorf("front is required")
		}
		r.Front.Module = strings.TrimSpace(r.Front.Module)
		r.Front.Entry = strings.Trim(strings.TrimSpace(r.Front.Entry), "/")
		if r.Front.Files == nil {
			r.Front.Files = map[string]FrontFile{}
		}
		clean := map[string]FrontFile{}
		for name, file := range r.Front.Files {
			n := strings.Trim(path.Clean("/"+name), "/")
			if n == "" || strings.Contains(n, "..") {
				return fmt.Errorf("front file %q is not a safe path", name)
			}
			if file.ContentType == "" {
				file.ContentType = contentTypeFor(n)
			}
			clean[n] = file
		}
		r.Front.Files = clean
		if r.Front.Module == "" && len(r.Front.Files) == 0 {
			return fmt.Errorf("front needs files or a module URL")
		}
		if r.Front.Entry == "" {
			r.Front.Entry = pickEntry(r.Front.Files)
		}
		if r.Title == "" {
			r.Title = "front"
		}
	default:
		return fmt.Errorf("kind must be %q or %q", RouteKindFlow, RouteKindFront)
	}
	return nil
}

func (in *AppInput) migrateLegacy() {
	for _, a := range in.Actions {
		id := strings.TrimSpace(a.ID)
		if id == "" {
			continue
		}
		if a.Kind == "flow" && a.Flow != nil && strings.TrimSpace(a.Flow.FlowID) != "" {
			mode := ContextNew
			ctx := ""
			if strings.TrimSpace(a.Flow.ContextID) != "" {
				mode = ContextExisting
				ctx = a.Flow.ContextID
			}
			in.Routes = append(in.Routes, Route{
				Path:    id,
				Methods: []string{"POST"},
				Kind:    RouteKindFlow,
				Title:   a.Title,
				Flow:    &FlowTarget{FlowID: a.Flow.FlowID, ContextMode: mode, ContextID: ctx},
			})
		}
	}
	if in.Form.Renderer != nil {
		files := map[string]FrontFile{}
		entry := "index.html"
		if code := strings.TrimSpace(in.Form.Renderer.Code); code != "" {
			files["renderer.js"] = FrontFile{ContentType: "text/javascript; charset=utf-8", Body: code}
			files["index.html"] = FrontFile{ContentType: "text/html; charset=utf-8", Body: legacyFrontHTML(in.Title)}
		} else if mod := strings.TrimSpace(in.Form.Renderer.Module); mod != "" {
			in.Routes = append(in.Routes, Route{
				Path:   "",
				Kind:   RouteKindFront,
				Title:  "front",
				Front:  &FrontTarget{Module: mod},
				Methods: []string{"GET"},
			})
			return
		}
		if len(files) > 0 {
			in.Routes = append(in.Routes, Route{
				Path:    "",
				Kind:    RouteKindFront,
				Title:   "front",
				Methods: []string{"GET"},
				Front:   &FrontTarget{Entry: entry, Files: files},
			})
		}
	}
}

func (d *AppDocument) migrateLegacy() {
	if len(d.Routes) > 0 {
		return
	}
	in := AppInput{Title: d.Title, Form: d.Form, Actions: d.Actions}
	in.migrateLegacy()
	d.Routes = in.Routes
	if d.Auth.Mode == "" {
		d.Auth.Mode = AuthModeOpen
		d.Auth.Method = AuthNone
	}
}

// Hydrate normalizes a stored document after decode.
func (d *AppDocument) Hydrate() {
	d.migrateLegacy()
	if d.Routes == nil {
		d.Routes = []Route{}
	}
	if d.Auth.Mode == "" {
		d.Auth.Mode = AuthModeOpen
		d.Auth.Method = AuthNone
	}
	d.FillPublic()
}

func normalizeMethods(in []string) []string {
	seen := map[string]struct{}{}
	var out []string
	for _, m := range in {
		u := strings.ToUpper(strings.TrimSpace(m))
		if u == "" {
			continue
		}
		if _, ok := seen[u]; ok {
			continue
		}
		seen[u] = struct{}{}
		out = append(out, u)
	}
	if len(out) == 0 {
		return []string{"POST"}
	}
	return out
}

func pickEntry(files map[string]FrontFile) string {
	for _, name := range []string{"index.html", "index.htm", "index.js", "main.js", "app.js"} {
		if _, ok := files[name]; ok {
			return name
		}
	}
	for name := range files {
		return name
	}
	return "index.html"
}

func contentTypeFor(name string) string {
	ext := strings.ToLower(path.Ext(name))
	switch ext {
	case ".html", ".htm":
		return "text/html; charset=utf-8"
	case ".js", ".mjs":
		return "text/javascript; charset=utf-8"
	case ".css":
		return "text/css; charset=utf-8"
	case ".json":
		return "application/json; charset=utf-8"
	case ".svg":
		return "image/svg+xml"
	case ".txt":
		return "text/plain; charset=utf-8"
	}
	if t := mime.TypeByExtension(ext); t != "" {
		return t
	}
	return "application/octet-stream"
}

func legacyFrontHTML(title string) string {
	if strings.TrimSpace(title) == "" {
		title = "App"
	}
	return `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>` + htmlEscape(title) + `</title>
</head>
<body>
  <p>This app now publishes short URLs. Call the flow routes from your own client, or replace this front.</p>
  <div id="root"></div>
  <script type="module" src="./renderer.js"></script>
</body>
</html>
`
}

func htmlEscape(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
	return r.Replace(s)
}

// MatchFlow returns the flow route for method+path, if any.
func (d *AppDocument) MatchFlow(method, reqPath string) *Route {
	reqPath = strings.Trim(reqPath, "/")
	method = strings.ToUpper(method)
	for i := range d.Routes {
		r := &d.Routes[i]
		if r.Kind != RouteKindFlow || r.Path != reqPath {
			continue
		}
		for _, m := range r.Methods {
			if m == method {
				return r
			}
		}
	}
	return nil
}

// MatchFront returns the front route and remaining file path for a GET.
func (d *AppDocument) MatchFront(reqPath string) (*Route, string) {
	reqPath = strings.Trim(reqPath, "/")
	var best *Route
	bestLen := -1
	for i := range d.Routes {
		r := &d.Routes[i]
		if r.Kind != RouteKindFront {
			continue
		}
		if r.Path == "" {
			if bestLen < 0 {
				best = r
				bestLen = 0
			}
			continue
		}
		if reqPath == r.Path || strings.HasPrefix(reqPath, r.Path+"/") {
			if len(r.Path) > bestLen {
				best = r
				bestLen = len(r.Path)
			}
		}
	}
	if best == nil {
		return nil, ""
	}
	rest := reqPath
	if best.Path != "" {
		rest = strings.TrimPrefix(reqPath, best.Path)
		rest = strings.Trim(rest, "/")
	}
	return best, rest
}
