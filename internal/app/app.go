package app

import (
	"blok/internal/app/server"
	"blok/internal/config"
	"blok/internal/database/postgres"
	"blok/internal/middleware"
	"blok/pkg/connection"
	"blok/pkg/logger"
	"context"

	"github.com/joho/godotenv"
	"go.uber.org/zap"
)

func Run() error {
	//env yukle
	godotenv.Load()
	ctx := context.Background()

	//intialize zap logger.
	logger, err := logger.NewZapLogger()
	if err != nil {
		return err
	}

	// intialize config.
	cfg := config.LoadConfig()

	// intialize databases.
	psqlDB, err := connection.NewDBConnection(ctx, cfg.Postgres)
	if err != nil {
		logger.Error("err: app.NewDB", zap.Error(err))
		return err
	}
	defer func() {
		psqlDB.Close()
		logger.Info("database connection successfully complated")
	}()

	// intialize psqlDataStore
	psqlDataStore := postgres.NewPSQLDBStore(psqlDB)

	mdwManager := middleware.NewMDWManager(*cfg)

	// intialize new server.
	srv := server.NewServer(logger, *cfg, psqlDataStore, *mdwManager)
	if err := srv.RunServer(); err != nil {
		logger.Error("app.srv.RunHttpServer", zap.Error(err))
	}

	return nil
}
