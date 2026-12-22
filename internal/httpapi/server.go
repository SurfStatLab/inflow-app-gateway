package httpapi

import (
	_ "embed"
	"errors"
	"log"
	"strings"
	"text/template"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/recover"

	"github.com/Inflowenger/inflow-app-gateway/internal/actions"
	"github.com/Inflowenger/inflow-app-gateway/internal/config"
	"github.com/Inflowenger/inflow-app-gateway/internal/models"
	"github.com/Inflowenger/inflow-app-gateway/internal/store"
)

//go:embed web/embed.html
var embedHTML string

// Server is the Fiber HTTP API.
type Server struct {
	cfg     config.Config
	store   *store.Store
	actions *actions.Dispatcher
	embedT  *template.Template
}

// New builds the HTTP server.
func New(cfg config.Config, st *store.Store, dispatcher *actions.Dispatcher) *Server {
	tmpl, err := template.New("embed").Parse(embedHTML)
	if err != nil {
		log.Fatalf("parse embed template: %v", err)
	}
	return &Server{cfg: cfg, store: st, actions: dispatcher, embedT: tmpl}
}

// Listen starts Fiber on cfg.ListenAddr.
func (s *Server) Listen() error {
	app := fiber.New(fiber.Config{
		AppName:      "inflow-app-gateway",
		ErrorHandler: errorHandler,
	})
	app.Use(recover.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: splitCSV(s.cfg.CORSOrigins),
		AllowMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders: []string{"Origin", "Content-Type", "Accept", "Authorization"},
	}))

	app.Get("/healthz", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{"ok": true, "service": "inflow-app-gateway"})
	})

	api := app.Group("/api")
	api.Post("/apps", s.createApp)
	api.Get("/apps", s.listApps)
	api.Get("/apps/:id", s.getApp)
	api.Put("/apps/:id", s.updateApp)
	api.Delete("/apps/:id", s.deleteApp)
	api.Post("/apps/:id/actions/:actionId", s.invokeAction)

	app.Get("/embed/:id", s.embedPage)

	log.Printf("listening on %s (auth deferred — gateway is open)", s.cfg.ListenAddr)
	return app.Listen(s.cfg.ListenAddr)
}

func (s *Server) createApp(c fiber.Ctx) error {
	var in models.AppInput
	if err := c.Bind().Body(&in); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid body")
	}
	if err := in.Validate(); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	doc, err := s.store.Create(c.Context(), in)
	if err != nil {
		return err
	}
	return c.Status(fiber.StatusCreated).JSON(doc)
}

func (s *Server) listApps(c fiber.Ctx) error {
	docs, err := s.store.List(c.Context())
	if err != nil {
		return err
	}
	return c.JSON(docs)
}

func (s *Server) getApp(c fiber.Ctx) error {
	doc, err := s.store.Get(c.Context(), c.Params("id"))
	if err != nil {
		return mapStoreErr(err)
	}
	return c.JSON(doc)
}

func (s *Server) updateApp(c fiber.Ctx) error {
	var in models.AppInput
	if err := c.Bind().Body(&in); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid body")
	}
	if err := in.Validate(); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	doc, err := s.store.Update(c.Context(), c.Params("id"), in)
	if err != nil {
		return mapStoreErr(err)
	}
	return c.JSON(doc)
}

func (s *Server) deleteApp(c fiber.Ctx) error {
	if err := s.store.Delete(c.Context(), c.Params("id")); err != nil {
		return mapStoreErr(err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (s *Server) invokeAction(c fiber.Ctx) error {
	doc, err := s.store.Get(c.Context(), c.Params("id"))
	if err != nil {
		return mapStoreErr(err)
	}
	actionID := c.Params("actionId")
	var action *models.Action
	for i := range doc.Actions {
		if doc.Actions[i].ID == actionID {
			action = &doc.Actions[i]
			break
		}
	}
	if action == nil {
		return fiber.NewError(fiber.StatusNotFound, "action not found")
	}

	var body models.ActionInvokeBody
	if len(c.Body()) > 0 {
		if err := c.Bind().Body(&body); err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "invalid body")
		}
	}

	result := s.actions.Invoke(c.Context(), *action, body)
	status := fiber.StatusOK
	if !result.OK {
		status = fiber.StatusBadGateway
		if strings.Contains(result.Error, "not configured") {
			status = fiber.StatusServiceUnavailable
		}
	}
	return c.Status(status).JSON(result)
}

func (s *Server) embedPage(c fiber.Ctx) error {
	id := c.Params("id")
	if _, err := s.store.Get(c.Context(), id); err != nil {
		return mapStoreErr(err)
	}

	var buf strings.Builder
	if err := s.embedT.Execute(&buf, map[string]string{"AppID": id}); err != nil {
		return err
	}
	c.Set(fiber.HeaderContentType, "text/html; charset=utf-8")
	return c.SendString(buf.String())
}

func mapStoreErr(err error) error {
	if errors.Is(err, store.ErrNotFound) {
		return fiber.NewError(fiber.StatusNotFound, "app not found")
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
