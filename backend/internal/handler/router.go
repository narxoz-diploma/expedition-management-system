package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"github.com/narxoz-diploma/expedition-management-system/backend/internal/apperr"
	"github.com/narxoz-diploma/expedition-management-system/backend/internal/middleware"
	"github.com/narxoz-diploma/expedition-management-system/backend/internal/service"
)

type Deps struct {
	Log          logrus.FieldLogger
	Tokens       middleware.TokenParser
	CORSOrigins  []string
	Auth         *service.AuthService
	Profiles     *service.ProfileService
	Orgs         *service.OrganizationService
	Members      *service.MembershipService
	Events       *service.EventService
	Registration *service.RegistrationService
	Attendance   *service.AttendanceService
	Strikes      *service.StrikeService
	Files        *service.FileService
	Gear         *service.GearService
	Admin        *service.AdminService
	Stats        *service.StatsService
	Ready        func() error
}

func NewRouter(d Deps) *gin.Engine {
	r := gin.New()
	r.MaxMultipartMemory = maxUploadSize
	r.Use(
		middleware.RequestID(),
		middleware.Logger(d.Log),
		middleware.Recovery(d.Log),
		middleware.CORS(d.CORSOrigins),
		middleware.Errors(d.Log),
	)
	r.NoRoute(func(c *gin.Context) {
		fail(c, apperr.NotFound(apperr.CodeNotFound, "Такого адреса в API нет"))
	})

	r.GET("/health", func(c *gin.Context) {
		if err := d.Ready(); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unavailable"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	media := NewMediaHandler(d.Files)
	auth := NewAuthHandler(d.Auth)
	me := NewMeHandler(d.Profiles, d.Orgs, d.Files, d.Gear)
	orgs := NewOrganizationHandler(d.Orgs, d.Members, d.Events, d.Files, d.Gear, d.Strikes)
	members := NewMembershipHandler(d.Members)
	events := NewEventHandler(d.Events, d.Registration, d.Attendance, d.Strikes, d.Files, d.Gear)
	admin := NewAdminHandler(d.Admin, d.Profiles)
	stats := NewStatsHandler(d.Stats)

	api := r.Group("/api/v1", middleware.Authenticate(d.Tokens))
	required := middleware.RequireAuth()

	api.GET("/media/*key", media.Get)

	api.POST("/auth/register", auth.Register)
	api.POST("/auth/login", auth.Login)
	api.POST("/auth/refresh", auth.Refresh)
	api.POST("/auth/logout", auth.Logout)
	api.PUT("/auth/password", required, auth.ChangePassword)

	my := api.Group("/me", required)
	my.GET("", me.Get)
	my.DELETE("", me.Delete)
	my.PUT("/profile", me.SaveProfile)
	my.PUT("/avatar", me.SetAvatar)
	my.PUT("/team-card", me.SaveTeamCard)
	my.GET("/events", me.Events)
	my.GET("/organizations", me.Organizations)
	my.GET("/gear", me.Gear)
	my.PUT("/gear/:gearId", me.SetGear)

	api.GET("/orgs", orgs.List)
	api.POST("/orgs", required, orgs.Create)

	org := api.Group("/orgs/:org", OrgAccess(d.Orgs))
	org.GET("", orgs.Get)
	org.PATCH("", required, orgs.Update)
	org.DELETE("", required, orgs.Delete)
	org.GET("/stats", orgs.Stats)
	org.GET("/dashboard", required, stats.Dashboard)
	org.GET("/team", orgs.Team)
	org.GET("/events", orgs.Events)
	org.POST("/events", required, orgs.CreateEvent)
	org.GET("/photos/hero", orgs.HeroPhotos)
	org.GET("/photos/recent", orgs.RecentPhotos)
	org.GET("/gear", orgs.Gear)
	org.GET("/waivers", orgs.Waivers)
	org.PUT("/waivers/:kind", required, orgs.SetWaiver)
	org.DELETE("/waivers/:kind", required, orgs.RemoveWaiver)
	org.GET("/strike-settings", orgs.StrikeSettings)
	org.PUT("/strike-settings", required, orgs.UpdateStrikeSettings)
	org.GET("/strikes", required, orgs.Strikes)
	org.GET("/me/strikes", required, orgs.MyStrikes)

	org.POST("/membership/request", required, members.Request)
	org.POST("/membership/code", required, members.RedeemCode)
	org.DELETE("/membership", required, members.Leave)
	org.GET("/members/staff", members.Staff)
	org.GET("/members/applicants", required, members.Applicants)
	org.GET("/members/directory", required, members.Directory)
	org.GET("/members/stale", required, members.Stale)
	org.PUT("/members/:userId/status", required, members.SetStatus)
	org.PUT("/members/:userId/role", required, members.SetRole)
	org.PUT("/members/:userId/team-card", required, members.SetTeamCard)
	org.PUT("/members/:userId/chat-status", required, members.SetChatStatus)
	org.POST("/members/:userId/ban", required, members.Ban)
	org.DELETE("/members/:userId/ban", required, members.Unban)
	org.DELETE("/members/:userId", required, members.Remove)
	org.GET("/invite-codes", required, members.InviteCodes)
	org.POST("/invite-codes", required, members.CreateInviteCode)
	org.GET("/known-phones", required, members.KnownPhones)
	org.POST("/known-phones", required, members.ImportPhones)

	api.GET("/events", events.Search)
	api.GET("/events/batch", events.ByIDs)
	api.GET("/events/:id", events.Get)
	api.GET("/events/:id/meeting-point", events.MeetingPoint)
	api.GET("/events/:id/leaders", events.Leaders)
	api.GET("/events/:id/photos", events.Photos)

	ev := api.Group("/events/:id", required)
	ev.PUT("", events.Update)
	ev.DELETE("", events.Delete)
	ev.POST("/publish", events.Publish)
	ev.POST("/unpublish", events.Unpublish)
	ev.POST("/cancel", events.Cancel)
	ev.GET("/registration", events.MyRegistration)
	ev.POST("/registration", events.Register)
	ev.DELETE("/registration", events.CancelRegistration)
	ev.GET("/roster", events.Roster)
	ev.GET("/chat-roster", events.ChatRoster)
	ev.POST("/participants", events.AddParticipant)
	ev.DELETE("/participants/:userId", events.RemoveParticipant)
	ev.PUT("/participants/:userId/chat-status", events.SetChatStatus)
	ev.POST("/waitlist/:userId/take", events.TakeFromWaitlist)
	ev.GET("/attendance", events.AttendanceRoster)
	ev.POST("/attendance/complete-all", events.CompleteAll)
	ev.PUT("/attendance/:userId", events.MarkAttendance)
	ev.DELETE("/attendance/:userId", events.ClearAttendance)
	ev.GET("/excuses", events.Excuses)
	ev.PUT("/excuses", events.Excuse)
	ev.POST("/leaders", events.AddLeader)
	ev.DELETE("/leaders/:userId", events.RemoveLeader)
	ev.POST("/transfer", events.Transfer)
	ev.POST("/photos", events.AddPhoto)
	ev.PUT("/photos/order", events.ReorderPhotos)

	api.DELETE("/photos/:photoId", required, events.DeletePhoto)
	api.PUT("/photos/:photoId/featured", required, events.SetPhotoFeatured)

	adm := api.Group("/admin", required)
	adm.GET("/users", admin.Users)
	adm.PUT("/users/:id/role", admin.SetRole)
	adm.DELETE("/users/:id", admin.DeleteUser)

	return r
}
