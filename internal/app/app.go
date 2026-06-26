package app

import (
	"blok/internal/app/server"
	"blok/internal/config"
	"blok/internal/database/postgres"
	"blok/internal/middleware"
	likeservice "blok/internal/service/like"
	"blok/pkg/cache"
	"blok/pkg/connection"
	"blok/pkg/logger"
	"blok/pkg/ws"
	"context"

	"github.com/joho/godotenv"
	"go.uber.org/zap"
)

func Run() error {
	// env ýükle
	godotenv.Load()
	ctx := context.Background()

	// initialize zap logger
	logger, err := logger.NewZapLogger()
	if err != nil {
		return err
	}

	// initialize config
	cfg := config.LoadConfig()

	// initialize PostgreSQL
	psqlDB, err := connection.NewDBConnection(ctx, cfg.Postgres)
	if err != nil {
		logger.Error("err: app.NewDB", zap.Error(err))
		return err
	}
	defer func() {
		psqlDB.Close()
		logger.Info("database connection successfully completed")
	}()

	// initialize Redis
	redisClient, err := cache.NewRedisClient(
		cfg.Redis.Host,
		cfg.Redis.Port,
		cfg.Redis.Password,
		cfg.Redis.DB,
	)
	if err != nil {
		logger.Error("redis connection failed", zap.Error(err))
		return err
	}
	defer redisClient.Close()
	logger.Info("redis connection successfully established")

	// initialize psqlDataStore
	psqlDataStore := postgres.NewPSQLDBStore(psqlDB)

	// initialize middleware manager
	mdwManager := middleware.NewMDWManager(*cfg)

	// initialize like count service (Redis + DB)
	likeCountService := likeservice.NewCountService(redisClient, psqlDB)

	// start sync scheduler (every 1 minute)
	likeservice.StartSyncScheduler(ctx, logger, likeCountService)

	// initialize WebSocket manager (with cleanup)
	wsManager := ws.NewManager()
	go wsManager.StartCleanup() // öli baglanyşyklary arassalaýar
	defer wsManager.Stop()

	// initialize new server (wsManager-i geçirýäris)
	srv := server.NewServer(logger, *cfg, psqlDataStore, psqlDB, *mdwManager, redisClient, likeCountService, wsManager)
	if err := srv.RunServer(); err != nil {
		logger.Error("app.srv.RunHttpServer", zap.Error(err))
		return err
	}

	return nil
}
