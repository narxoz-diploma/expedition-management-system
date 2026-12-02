// @title           Expedition Management API
// @version         1.0
// @description     API платформы для клубов и организаторов походов и туров: организации, участники, события, запись с очередью, явка, отметки, файлы.
// @description     Ошибки приходят в виде {"error": {"code", "message", "fields"}}: code машинный, его переводит фронт.
// @BasePath        /api/v1
// @securityDefinitions.apikey  BearerAuth
// @in                          header
// @name                        Authorization
// @description                 Access-токен в виде "Bearer <token>". Выдаётся /auth/login и /auth/register.
package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"

	_ "github.com/narxoz-diploma/expedition-management-system/backend/docs"
	"github.com/narxoz-diploma/expedition-management-system/backend/internal/app"
	"github.com/narxoz-diploma/expedition-management-system/backend/internal/auth"
	"github.com/narxoz-diploma/expedition-management-system/backend/internal/config"
	"github.com/narxoz-diploma/expedition-management-system/backend/internal/database"
	"github.com/narxoz-diploma/expedition-management-system/backend/internal/storage"
	"github.com/narxoz-diploma/expedition-management-system/backend/migrations"
	"github.com/narxoz-diploma/expedition-management-system/backend/seed"
)

func main() {
	log := logrus.New()
	if err := run(log); err != nil {
		log.WithError(err).Fatal("Service stopped")
	}
}

func run(log *logrus.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if level, err := logrus.ParseLevel(cfg.LogLevel); err == nil {
		log.SetLevel(level)
	}
	if cfg.LogFormat == "json" {
		log.SetFormatter(&logrus.JSONFormatter{})
	}
	gin.SetMode(gin.ReleaseMode)

	db, err := database.Open(cfg.DatabaseURL)
	if err != nil {
		return err
	}
	if cfg.MigrateOnStart {
		if err := database.Migrate(db, migrations.FS); err != nil {
			return err
		}
		log.Info("Migrations applied")
	}
	if cfg.SeedOnStart {
		if err := database.Seed(db, seed.FS); err != nil {
			return err
		}
		log.Info("Seed data applied")
	}

	files, err := storage.NewMinio(cfg.Minio.Endpoint, cfg.Minio.AccessKey, cfg.Minio.SecretKey,
		cfg.Minio.Bucket, cfg.Minio.UseSSL)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	if err := files.EnsureBucket(ctx); err != nil {
		log.WithError(err).Warn("Bucket check failed, uploads may not work")
	}
	cancel()

	router := app.NewRouter(app.Options{
		DB:          db,
		Files:       files,
		Tokens:      auth.NewTokenManager(cfg.JWTSecret, cfg.AccessTTL, cfg.RefreshTTL),
		Log:         log,
		CORSOrigins: cfg.CORSOrigins,
	})

	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       60 * time.Second,
		WriteTimeout:      60 * time.Second,
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	serveErr := make(chan error, 1)
	go func() {
		log.WithField("addr", cfg.HTTPAddr).Info("API started")
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serveErr <- err
		}
	}()

	select {
	case err := <-serveErr:
		return err
	case <-stop:
	}
	log.Info("Shutting down")
	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancelShutdown()
	return server.Shutdown(shutdownCtx)
}
