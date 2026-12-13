// Package app собирает приложение из частей: репозитории, сервисы, роутер.
// Одна сборка на запуск и на интеграционные тесты, чтобы тесты проверяли
// ровно то, что работает в бою.
package app

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"

	"github.com/narxoz-diploma/expedition-management-system/backend/internal/auth"
	"github.com/narxoz-diploma/expedition-management-system/backend/internal/handler"
	"github.com/narxoz-diploma/expedition-management-system/backend/internal/repository"
	"github.com/narxoz-diploma/expedition-management-system/backend/internal/service"
)

type Options struct {
	DB          *gorm.DB
	Files       service.FileStorage
	Tokens      *auth.TokenManager
	Log         logrus.FieldLogger
	CORSOrigins []string
}

func NewRouter(o Options) *gin.Engine {
	db := o.DB
	tx := repository.NewTxManager(db)
	users := repository.NewUserRepository(db)
	refresh := repository.NewTokenRepository(db)
	orgs := repository.NewOrganizationRepository(db)
	members := repository.NewMemberRepository(db)
	events := repository.NewEventRepository(db)
	regs := repository.NewRegistrationRepository(db)
	gear := repository.NewGearRepository(db)

	// Запись спрашивает отметки, а снятие отметки двигает очередь записи:
	// цикл замыкается после создания обоих сервисов.
	guard := service.NewEventGuard(events, members)
	strikes := service.NewStrikeService(regs, events, guard, tx, o.Log)
	registration := service.NewRegistrationService(events, regs, members, users, strikes, guard, tx, o.Log)
	strikes.SetFiller(registration)
	membership := service.NewMembershipService(orgs, members, registration, tx, o.Log)

	return handler.NewRouter(handler.Deps{
		Log:          o.Log,
		Tokens:       o.Tokens,
		CORSOrigins:  o.CORSOrigins,
		Auth:         service.NewAuthService(users, refresh, o.Tokens, tx, o.Log),
		Profiles:     service.NewProfileService(users, members, events, regs, membership, registration, o.Files, tx, o.Log),
		Orgs:         service.NewOrganizationService(orgs, members, events, gear, tx, o.Log),
		Members:      membership,
		Events:       service.NewEventService(events, orgs, members, regs, registration, guard, tx, o.Log),
		Registration: registration,
		Attendance:   service.NewAttendanceService(events, regs, members, guard, tx, o.Log),
		Strikes:      strikes,
		Files:        service.NewFileService(events, orgs, users, guard, o.Files, o.Log),
		Gear:         service.NewGearService(gear, guard, o.Log),
		Admin:        service.NewAdminService(users, o.Log),
		Stats:        service.NewStatsService(repository.NewStatsRepository(db)),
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
}
