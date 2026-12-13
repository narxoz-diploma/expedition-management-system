package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/narxoz-diploma/expedition-management-system/backend/internal/dto"
	"github.com/narxoz-diploma/expedition-management-system/backend/internal/service"
)

type StatsHandler struct {
	stats *service.StatsService
}

func NewStatsHandler(stats *service.StatsService) *StatsHandler {
	return &StatsHandler{stats: stats}
}

// Dashboard godoc
// @Summary      Статистика проведённых событий
// @Description  Только лидеры и админы организации. Период - 3, 6 или 12 месяцев, 0 - за всё время.
// @Tags         organizations
// @Produce      json
// @Security     BearerAuth
// @Param        org     path      string  true   "slug организации"
// @Param        months  query     int     false  "Период в месяцах"  default(12)
// @Success      200     {object}  dto.DashboardDTO
// @Failure      403     {object}  dto.ErrorResponse
// @Router       /orgs/{org}/dashboard [get]
func (h *StatsHandler) Dashboard(c *gin.Context) {
	dashboard, months, err := h.stats.Dashboard(c.Request.Context(), orgAccess(c), queryInt(c, "months", 12))
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.NewDashboard(dashboard, months))
}
