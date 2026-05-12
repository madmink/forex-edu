package controller

import (
	"fmt"
	"forex-edu/app/controller/handler"
	"forex-edu/app/controller/handler/middleware"
	"forex-edu/app/controller/handler/middleware/requestid"
	"forex-edu/config"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/newrelic/go-agent/v3/newrelic"
)

type Controller struct {
	userHandler handler.UserHandler
	cfg         *config.ApplicationConfig
}

func NewController(userHandler handler.UserHandler, cfg *config.ApplicationConfig) *Controller {
	return &Controller{
		userHandler: userHandler,
		cfg:         cfg,
	}
}

func (c *Controller) StartRoute(app *newrelic.Application) *http.Server {
	r := chi.NewRouter()

	r.Use(middleware.Middleware(app))

	srv := &http.Server{
		Handler:      r,
		Addr:         fmt.Sprintf(":%d", c.cfg.Port.Service),
		WriteTimeout: c.cfg.Port.ServiceTimeout * time.Second,
		ReadTimeout:  c.cfg.Port.ServiceTimeout * time.Second,
	}

	r.Route("/v1", func(r chi.Router) {
		r.Use(middleware.GetLogMiddleware(*c.cfg))
		r.Get("/api/auth/google/start", requestid.SetRequestID(c.userHandler.UserRegistration))
		r.Get("/api/auth/google/callback", requestid.SetRequestID(c.userHandler.GoogleCallback))
	})

	return srv
}
