package server

import (
	"blok/docs"
	"blok/internal/config"
	"blok/internal/database"
	"blok/internal/middleware"
	likeservice "blok/internal/service/like"
	"blok/pkg/cache"
	"blok/pkg/connection"
	"blok/pkg/logger"
	"blok/pkg/ws"
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"
	fiberSwagger "github.com/swaggo/fiber-swagger"
	"go.uber.org/zap"
)

type Server struct {
	server           *fiber.App
	cfg              config.BlokConfig
	logger           logger.Logger
	psqlStore        database.PSQLDBStore
	db               connection.DB
	middleware       middleware.MDWManager
	redisClient      *cache.RedisClient
	likeCountService *likeservice.CountService
	wsManager        *ws.Manager
}

func NewServer(
	logger logger.Logger,
	cfg config.BlokConfig,
	psqlStore database.PSQLDBStore,
	db connection.DB,
	middleware middleware.MDWManager,
	redisClient *cache.RedisClient,
	likeCountService *likeservice.CountService,
	wsManager *ws.Manager,
) *Server {
	return &Server{
		cfg:              cfg,
		logger:           logger,
		psqlStore:        psqlStore,
		db:               db,
		server:           fiber.New(),
		middleware:       middleware,
		redisClient:      redisClient,
		likeCountService: likeCountService,
		wsManager:        wsManager,
	}
}

func (s *Server) RunServer() error {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	// Recover middleware
	s.server.Use(recover.New())

	// CORS middleware
	s.server.Use(cors.New(cors.Config{
		AllowOrigins:     "*",
		AllowHeaders:     "Origin, Content-Type, Accept, Authorization, X-Request-ID, X-API-KEY",
		AllowMethods:     "GET, POST, PUT, DELETE, OPTIONS",
		AllowCredentials: false,
	}))

	// Logger middleware
	s.server.Use(func(c *fiber.Ctx) error {
		start := time.Now()
		s.logger.Info("incoming request",
			zap.String("method", c.Method()),
			zap.String("path", c.Path()),
			zap.String("ip", c.IP()),
		)
		c.Locals("logger", s.logger)
		err := c.Next()
		s.logger.Info("request completed",
			zap.String("method", c.Method()),
			zap.String("path", c.Path()),
			zap.Int("status", c.Response().StatusCode()),
			zap.Duration("duration", time.Since(start)),
		)
		return err
	})

	// Swagger (not in production)
	if s.cfg.Server.Env != "prod" {
		s.server.Get("/swagger/*", fiberSwagger.WrapHandler)
		docs.SwaggerInfo.Host = s.cfg.Server.EndPoint
	}

	// Static files
	s.server.Static("/uploads", "./uploads")

	// Health check
	s.server.Get("/ping", func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": "pong"})
	})

	// Map all routes
	s.MapHandlers()

	// Start server
	go func() {
		addr := "0.0.0.0:" + s.cfg.Server.Port
		s.logger.Info("server starting", zap.String("addr", addr))
		if err := s.server.Listen(addr); err != nil && !errors.Is(err, http.ErrServerClosed) {
			s.logger.Error("error running http port", zap.Error(err))
		}
	}()

	// Wait for interrupt signal
	<-quit
	s.logger.Info("got interruption signal")

	// Graceful shutdown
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
		s.logger.Info("server shutdown completed")
		return nil
	case <-ctx.Done():
		s.logger.Error("shutdown timeout", zap.Error(ctx.Err()))
		return ctx.Err()
	}
}
