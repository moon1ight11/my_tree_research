package eventhandler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"my_tree_research/internal/delivery/httperrors"
	"my_tree_research/internal/delivery/middleware"
	"my_tree_research/internal/domain"
)

// List godoc
// @Summary Все события пользователя
// @Tags events
// @Security CookieAuth
// @Produce json
// @Success 200 {array} domain.LifeEvent
// @Failure 401 {object} httperrors.Response
// @Router /private/events [get]
func (h *EventHandler) List(c *gin.Context) {
	userID := middleware.UserID(c)
	events, err := h.uc.List(c.Request.Context(), userID)
	if err != nil {
		httperrors.Write(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, events)
}

// Create godoc
// @Summary Создать событие
// @Tags events
// @Security CookieAuth
// @Accept json
// @Produce json
// @Param id path string true "UUID человека"
// @Param request body EventRequest true "событие"
// @Success 201 {object} domain.LifeEvent
// @Failure 400 {object} httperrors.Response
// @Failure 404 {object} httperrors.Response
// @Router /private/people/{id}/events [post]
func (h *EventHandler) Create(c *gin.Context) {
	userID := middleware.UserID(c)

	personID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		httperrors.Write(c, domain.ErrInvalidData, h.logger)
		return
	}

	var req EventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httperrors.Write(c, domain.ErrInvalidData, h.logger)
		return
	}

	created, err := h.uc.Create(c.Request.Context(), userID, personID, req.toDomain())
	if err != nil {
		httperrors.Write(c, err, h.logger)
		return
	}

	c.JSON(http.StatusCreated, created)
}

// Update godoc
// @Summary Обновить событие
// @Tags events
// @Security CookieAuth
// @Accept json
// @Produce json
// @Param id path string true "UUID события"
// @Param request body EventRequest true "событие"
// @Success 200 {object} domain.LifeEvent
// @Failure 400 {object} httperrors.Response
// @Failure 404 {object} httperrors.Response
// @Router /private/events/{id} [put]
func (h *EventHandler) Update(c *gin.Context) {
	userID := middleware.UserID(c)

	eventID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		httperrors.Write(c, domain.ErrInvalidData, h.logger)
		return
	}

	var req EventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httperrors.Write(c, domain.ErrInvalidData, h.logger)
		return
	}

	updated, err := h.uc.Update(c.Request.Context(), userID, eventID, req.toDomain())
	if err != nil {
		httperrors.Write(c, err, h.logger)
		return
	}

	c.JSON(http.StatusOK, updated)
}

// Delete godoc
// @Summary Удалить событие
// @Tags events
// @Security CookieAuth
// @Param id path string true "UUID события"
// @Success 204
// @Failure 404 {object} httperrors.Response
// @Router /private/events/{id} [delete]
func (h *EventHandler) Delete(c *gin.Context) {
	userID := middleware.UserID(c)

	eventID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		httperrors.Write(c, domain.ErrInvalidData, h.logger)
		return
	}

	if err := h.uc.Delete(c.Request.Context(), userID, eventID); err != nil {
		httperrors.Write(c, err, h.logger)
		return
	}

	c.Status(http.StatusNoContent)
}
