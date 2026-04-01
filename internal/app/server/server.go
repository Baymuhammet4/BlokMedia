package server

import (
	"blok/docs"
	"blok/internal/config"
	"blok/internal/database"
	"blok/internal/middleware"
	"blok/pkg/logger"
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	fiberSwagger "github.com/swaggo/fiber-swagger"
	"go.uber.org/zap"
)

type Server struct {
	server     *fiber.App
	cfg        config.BlokConfig
	logger     logger.Logger
	psqlStore  database.PSQLDBStore
	middleware middleware.MDWManager
}

func NewServer(logger logger.Logger, cfg config.BlokConfig, psqlStore database.PSQLDBStore, middleware middleware.MDWManager) *Server {
	return &Server{cfg: cfg, logger: logger, psqlStore: psqlStore, server: fiber.New(), middleware: middleware}
}

func (s *Server) RunServer() error {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	if s.cfg.Server.Env != "prod" {
		s.server.Get("/swagger/*", fiberSwagger.WrapHandler)
		docs.SwaggerInfo.Host = s.cfg.Server.EndPoint
	}

	s.server.Static("/uploads", "./uploads")

	s.MapHandlers()

	go func() {
		if err := s.server.Listen("0.0.0.0:" + s.cfg.Server.Port); err != nil && !errors.Is(err, http.ErrServerClosed) {
			s.logger.Error("error running http port", zap.Error(err))
		}
	}()

	<-quit
	s.logger.Info("got interruption signal")

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()

	shutdownCh := make(chan struct{})
	go func() {
		if err := s.server.Shutdown(); err != nil {
			s.logger.Error("error shutting down fiber app", zap.Error(err))
		}
		close(shutdownCh)
	}()

	select {
	case <-shutdownCh:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
