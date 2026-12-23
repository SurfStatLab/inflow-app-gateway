package httpapi

import (
	_ "embed"
	"errors"
	"io/fs"
	"log"
	"net/http"
	"path"
	"strings"
	"text/template"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/recover"

	gwdocs "github.com/Inflowenger/inflow-app-gateway/docs"
	"github.com/Inflowenger/inflow-app-gateway/internal/config"
	"github.com/Inflowenger/inflow-app-gateway/internal/flomorphic"
	"github.com/Inflowenger/inflow-app-gateway/internal/hooks"
	"github.com/Inflowenger/inflow-app-gateway/internal/models"
	"github.com/Inflowenger/inflow-app-gateway/internal/store"
)

//go:embed web/embed.html
var embedHTML string

//go:embed web/playground.html
var playgroundHTML string

//go:embed web/docs.html
var docsHubHTML string

// Server is the Fiber HTTP API.
type Server struct {
	cfg     config.Config
	store   *store.Store
	flo     *flomorphic.Client
	hooks   *hooks.Provisioner
	embedT  *template.Template
}

// New builds the HTTP server.
func New(cfg config.Config, st *store.Store, flo *flomorphic.Client) *Server {
	tmpl, err := template.New("embed").Parse(embedHTML)
	if err != nil {
		log.Fatalf("parse embed template: %v", err)
	}
	return &Server{
		cfg:    cfg,
		store:  st,
		flo:    flo,
		hooks:  &hooks.Provisioner{Flo: flo, HookAllowIP: cfg.HookAllowIP},
		embedT: tmpl,
	}
}

// Listen starts Fiber on cfg.ListenAddr.
func (s *Server) Listen() error {
	app := fiber.New(fiber.Config{
		AppName:      "inflow-app-gateway",
		ErrorHandler: errorHandler,
		BodyLimit:    4 << 20,
	})
	app.Use(recover.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: splitCSV(s.cfg.CORSOrigins),
		AllowMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS", "HEAD"},
		AllowHeaders: []string{"Origin", "Content-Type", "Accept", "Authorization", "X-Signature"},
	}))

	app.Get("/healthz", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{"ok": true, "service": "inflow-app-gateway"})
	})
	app.Get("/playground", func(c fiber.Ctx) error {
		c.Set(fiber.HeaderContentType, "text/html; charset=utf-8")
		return c.SendString(playgroundHTML)
	})
	app.Get("/docs", s.docsHub)
	app.Get("/docs/", s.docsHub)
	app.Get("/docs/:name", s.docsFile)

	api := app.Group("/api")
	api.Post("/apps", s.createApp)
	api.Get("/apps", s.listApps)
	api.Get("/apps/:id", s.getApp)
	api.Put("/apps/:id", s.updateApp)
	api.Delete("/apps/:id", s.deleteApp)

	app.Get("/embed/:id", s.embedPage)
	app.All("/a/:key", s.serveApp)
	app.All("/a/:key/*", s.serveApp)

	log.Printf("listening on %s (admin API still open; flow URLs delegate auth to FloMorphic webhooks)", s.cfg.ListenAddr)
	return app.Listen(s.cfg.ListenAddr)
}

func (s *Server) docsHub(c fiber.Ctx) error {
	c.Set(fiber.HeaderContentType, "text/html; charset=utf-8")
	return c.SendString(docsHubHTML)
}

func (s *Server) docsFile(c fiber.Ctx) error {
	name := path.Base(c.Params("name"))
	if name == "." || name == ".." || name == "fs.go" || !strings.HasSuffix(name, ".md") {
		return fiber.NewError(fiber.StatusNotFound, "doc not found")
	}
	body, err := fs.ReadFile(gwdocs.FS, name)
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, "doc not found")
	}
	c.Set(fiber.HeaderContentType, "text/markdown; charset=utf-8")
	return c.Send(body)
}

func (s *Server) createApp(c fiber.Ctx) error {
	in, err := bindApp(c)
	if err != nil {
		return err
	}
	if err := requireSecretOnCreate(in); err != nil {
		return err
	}
	if err := s.hooks.Bind(c.Context(), in.Title, in.Auth, in.Routes); err != nil {
		return fiber.NewError(fiber.StatusBadGateway, err.Error())
	}
	doc, err := s.store.Create(c.Context(), in)
	if err != nil {
		return mapStoreErr(err)
	}
	return c.Status(fiber.StatusCreated).JSON(present(doc))
}

func (s *Server) listApps(c fiber.Ctx) error {
	docs, err := s.store.List(c.Context())
	if err != nil {
		return err
	}
	out := make([]models.AppDocument, 0, len(docs))
	for i := range docs {
		out = append(out, present(&docs[i]))
	}
	return c.JSON(out)
}

func (s *Server) getApp(c fiber.Ctx) error {
	doc, err := s.store.Get(c.Context(), c.Params("id"))
	if err != nil {
		return mapStoreErr(err)
	}
	return c.JSON(present(doc))
}

func (s *Server) updateApp(c fiber.Ctx) error {
	in, err := bindApp(c)
	if err != nil {
		return err
	}
	existing, err := s.store.Get(c.Context(), c.Params("id"))
	if err != nil {
		return mapStoreErr(err)
	}
	if in.Auth.Secret == "" {
		in.Auth.Secret = existing.Auth.Secret
	}
	if in.Auth.Mode == models.AuthModeRequired && strings.TrimSpace(in.Auth.Secret) == "" && !existing.Auth.HasSecret {
		return fiber.NewError(fiber.StatusBadRequest, "auth.secret is required when the app requires authentication")
	}
	keepWebhookIDs(existing, &in)
	if err := s.hooks.Bind(c.Context(), in.Title, in.Auth, in.Routes); err != nil {
		return fiber.NewError(fiber.StatusBadGateway, err.Error())
	}
	doc, err := s.store.Update(c.Context(), existing.ID, in)
	if err != nil {
		return mapStoreErr(err)
	}
	return c.JSON(present(doc))
}

func (s *Server) deleteApp(c fiber.Ctx) error {
	if err := s.store.Delete(c.Context(), c.Params("id")); err != nil {
		return mapStoreErr(err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (s *Server) embedPage(c fiber.Ctx) error {
	doc, err := s.store.Get(c.Context(), c.Params("id"))
	if err != nil {
		return mapStoreErr(err)
	}
	if front, _ := doc.MatchFront(""); front != nil {
		return c.Redirect().To(doc.PublicPath + "/")
	}
	var buf strings.Builder
	if err := s.embedT.Execute(&buf, doc); err != nil {
		return err
	}
	c.Set(fiber.HeaderContentType, "text/html; charset=utf-8")
	return c.SendString(buf.String())
}

func (s *Server) serveApp(c fiber.Ctx) error {
	doc, err := s.store.GetByKey(c.Context(), c.Params("key"))
	if err != nil {
		return mapStoreErr(err)
	}
	rest := strings.Trim(c.Params("*"), "/")
	method := c.Method()

	if method == fiber.MethodOptions {
		return c.SendStatus(fiber.StatusNoContent)
	}

	if route := doc.MatchFlow(method, rest); route != nil {
		return s.proxyFlow(c, doc, route)
	}

	if method == fiber.MethodGet || method == fiber.MethodHead {
		if front, filePath := doc.MatchFront(rest); front != nil {
			return s.serveFront(c, doc, front, filePath)
		}
		if rest == "" {
			return s.embedFallback(c, doc)
		}
	}

	return fiber.NewError(fiber.StatusNotFound, "no route for this app URL")
}

func (s *Server) proxyFlow(c fiber.Ctx, doc *models.AppDocument, route *models.Route) error {
	if route.Flow == nil || strings.TrimSpace(route.Flow.WebhookSlug) == "" {
		return fiber.NewError(fiber.StatusServiceUnavailable, "flow URL is not bound to a FloMorphic webhook")
	}
	if s.flo == nil || !s.flo.Configured() {
		return fiber.NewError(fiber.StatusServiceUnavailable, "flomorphic is not configured")
	}

	hdr := make(http.Header)
	for k, vals := range c.GetReqHeaders() {
		for _, v := range vals {
			hdr.Add(k, v)
		}
	}
	status, upHdr, body, err := s.flo.ProxyHook(c.Context(), route.Flow.WebhookSlug, c.Method(), string(c.Request().URI().QueryString()), hdr, c.Body())
	if err != nil {
		return fiber.NewError(fiber.StatusBadGateway, err.Error())
	}
	if ct := upHdr.Get("Content-Type"); ct != "" {
		c.Set(fiber.HeaderContentType, ct)
	}
	return c.Status(status).Send(body)
}

func (s *Server) serveFront(c fiber.Ctx, doc *models.AppDocument, route *models.Route, filePath string) error {
	front := route.Front
	if front == nil {
		return fiber.NewError(fiber.StatusNotFound, "front is empty")
	}
	if front.Module != "" && filePath == "" {
		return c.Redirect().To(front.Module)
	}
	name := filePath
	if name == "" {
		name = front.Entry
	}
	file, ok := front.Files[name]
	if !ok && filePath != "" && front.Entry != "" && strings.Contains(c.Get("Accept"), "text/html") {
		file, ok = front.Files[front.Entry]
		name = front.Entry
	}
	if !ok {
		return fiber.NewError(fiber.StatusNotFound, "front file not found")
	}
	ct := file.ContentType
	if ct == "" {
		ct = "application/octet-stream"
	}
	c.Set(fiber.HeaderContentType, ct)
	if c.Method() == fiber.MethodHead {
		return c.SendStatus(fiber.StatusOK)
	}
	_ = doc
	return c.SendString(file.Body)
}

func (s *Server) embedFallback(c fiber.Ctx, doc *models.AppDocument) error {
	var buf strings.Builder
	if err := s.embedT.Execute(&buf, doc); err != nil {
		return err
	}
	c.Set(fiber.HeaderContentType, "text/html; charset=utf-8")
	return c.SendString(buf.String())
}

func bindApp(c fiber.Ctx) (models.AppInput, error) {
	var in models.AppInput
	if err := c.Bind().Body(&in); err != nil {
		return in, fiber.NewError(fiber.StatusBadRequest, "invalid body")
	}
	if err := in.Validate(); err != nil {
		return in, fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return in, nil
}

func requireSecretOnCreate(in models.AppInput) error {
	if in.Auth.Mode == models.AuthModeRequired && strings.TrimSpace(in.Auth.Secret) == "" {
		return fiber.NewError(fiber.StatusBadRequest, "auth.secret is required when the app requires authentication")
	}
	return nil
}

func keepWebhookIDs(existing *models.AppDocument, in *models.AppInput) {
	byFlow := map[string]models.FlowTarget{}
	for _, r := range existing.Routes {
		if r.Kind == models.RouteKindFlow && r.Flow != nil {
			byFlow[r.Flow.FlowID] = *r.Flow
		}
	}
	for i := range in.Routes {
		r := &in.Routes[i]
		if r.Kind != models.RouteKindFlow || r.Flow == nil {
			continue
		}
		if prev, ok := byFlow[r.Flow.FlowID]; ok {
			if r.Flow.WebhookID == "" {
				r.Flow.WebhookID = prev.WebhookID
			}
			if r.Flow.WebhookSlug == "" {
				r.Flow.WebhookSlug = prev.WebhookSlug
			}
		}
	}
}

func present(doc *models.AppDocument) models.AppDocument {
	out := *doc
	out.FillPublic()
	out.Redact()
	out.Form = models.Form{}
	out.Actions = nil
	return out
}

func mapStoreErr(err error) error {
	if errors.Is(err, store.ErrNotFound) {
		return fiber.NewError(fiber.StatusNotFound, "app not found")
	}
	if errors.Is(err, store.ErrSlugTaken) {
		return fiber.NewError(fiber.StatusConflict, "slug already in use")
	}
	return err
}

func errorHandler(c fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	msg := err.Error()
	var fe *fiber.Error
	if errors.As(err, &fe) {
		code = fe.Code
		msg = fe.Message
	}
	return c.Status(code).JSON(fiber.Map{"error": msg})
}

func splitCSV(s string) []string {
	var out []string
	for _, part := range strings.Split(s, ",") {
		if p := strings.TrimSpace(part); p != "" {
			out = append(out, p)
		}
	}
	if len(out) == 0 {
		return []string{"*"}
	}
	return out
}
