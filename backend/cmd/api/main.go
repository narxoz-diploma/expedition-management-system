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
	"github.com/narxoz-diploma/expedition-management-system/backend/internal/auth"
	"github.com/narxoz-diploma/expedition-management-system/backend/internal/config"
	"github.com/narxoz-diploma/expedition-management-system/backend/internal/database"
	"github.com/narxoz-diploma/expedition-management-system/backend/internal/handler"
	"github.com/narxoz-diploma/expedition-management-system/backend/internal/repository"
	"github.com/narxoz-diploma/expedition-management-system/backend/internal/service"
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

	tokens := auth.NewTokenManager(cfg.JWTSecret, cfg.AccessTTL, cfg.RefreshTTL)
	tx := repository.NewTxManager(db)
	users := repository.NewUserRepository(db)
	refresh := repository.NewTokenRepository(db)
	orgs := repository.NewOrganizationRepository(db)
	members := repository.NewMemberRepository(db)
	events := repository.NewEventRepository(db)
	regs := repository.NewRegistrationRepository(db)
	gear := repository.NewGearRepository(db)

	guard := service.NewEventGuard(events, members)
	strikes := service.NewStrikeService(regs, events, guard, tx, log)
	registration := service.NewRegistrationService(events, regs, members, users, strikes, guard, tx, log)
	strikes.SetFiller(registration)
	membership := service.NewMembershipService(orgs, members, registration, tx, log)

	router := handler.NewRouter(handler.Deps{
		Log:          log,
		Tokens:       tokens,
		CORSOrigins:  cfg.CORSOrigins,
		Auth:         service.NewAuthService(users, refresh, tokens, tx, log),
		Profiles:     service.NewProfileService(users, members, events, regs, membership, registration, files, tx, log),
		Orgs:         service.NewOrganizationService(orgs, members, events, gear, tx, log),
		Members:      membership,
		Events:       service.NewEventService(events, orgs, members, regs, registration, guard, tx, log),
		Registration: registration,
		Attendance:   service.NewAttendanceService(events, regs, members, guard, tx, log),
		Strikes:      strikes,
		Files:        service.NewFileService(events, orgs, users, guard, files, log),
		Gear:         service.NewGearService(gear, guard, log),
		Admin:        service.NewAdminService(users, log),
		Ready: func() error {
			sqlDB, err := db.DB()
			if err != nil {
				return err
			}
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			return sqlDB.PingContext(ctx)
		},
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
