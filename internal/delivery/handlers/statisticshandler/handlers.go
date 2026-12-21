package statisticshandler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"my_tree_research/internal/delivery/httperrors"
	"my_tree_research/internal/delivery/middleware"
)

// Get godoc
// @Summary Статистика по дереву
// @Tags statistics
// @Security CookieAuth
// @Produce json
// @Success 200 {object} domain.Statistics
// @Failure 401 {object} httperrors.Response
// @Router /private/statistics [get]
func (h *StatisticHandler) Get(c *gin.Context) {
	userID := middleware.UserID(c)

	stats, err := h.uc.Get(c.Request.Context(), userID)
	if err != nil {
		httperrors.Write(c, err, h.logger)
		return
	}

	c.JSON(http.StatusOK, stats)
}
