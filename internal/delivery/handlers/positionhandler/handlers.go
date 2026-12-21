package positionhandler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"my_tree_research/internal/delivery/httperrors"
	"my_tree_research/internal/delivery/middleware"
	"my_tree_research/internal/domain"
)

// List godoc
// @Summary Позиции узлов дерева
// @Tags positions
// @Security CookieAuth
// @Produce json
// @Success 200 {object} map[string]PositionResponse
// @Failure 401 {object} httperrors.Response
// @Router /private/positions [get]
func (h *PositionHandler) List(c *gin.Context) {
	userID := middleware.UserID(c)
	positions, err := h.uc.List(c.Request.Context(), userID)
	if err != nil {
		httperrors.Write(c, err, h.logger)
		return
	}
	resp := make(map[string]PositionResponse, len(positions))
	for _, p := range positions {
		resp[p.PersonID.String()] = PositionResponse{X: p.X, Y: p.Y}
	}
	c.JSON(http.StatusOK, resp)
}

// Save godoc
// @Summary Сохранить позицию человека
// @Tags positions
// @Security CookieAuth
// @Accept json
// @Produce json
// @Param id path string true "UUID человека"
// @Param request body PositionRequest true "координаты"
// @Success 204
// @Failure 400 {object} httperrors.Response
// @Failure 404 {object} httperrors.Response
// @Router /private/positions/{id} [put]
func (h *PositionHandler) Save(c *gin.Context) {
	userID := middleware.UserID(c)

	personID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		httperrors.Write(c, domain.ErrInvalidData, h.logger)
		return
	}

	var req PositionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httperrors.Write(c, domain.ErrInvalidData, h.logger)
		return
	}

	pos := domain.PersonPosition{PersonID: personID, X: req.X, Y: req.Y}
	if err := h.uc.Save(c.Request.Context(), userID, pos); err != nil {
		httperrors.Write(c, err, h.logger)
		return
	}

	c.Status(http.StatusNoContent)
}

// Reset godoc
// @Summary Сбросить все позиции
// @Tags positions
// @Security CookieAuth
// @Success 204
// @Failure 401 {object} httperrors.Response
// @Router /private/positions [delete]
func (h *PositionHandler) Reset(c *gin.Context) {
	userID := middleware.UserID(c)
	if err := h.uc.Reset(c.Request.Context(), userID); err != nil {
		httperrors.Write(c, err, h.logger)
		return
	}
	c.Status(http.StatusNoContent)
}
