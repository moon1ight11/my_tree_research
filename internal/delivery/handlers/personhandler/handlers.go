package personhandler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"my_tree_research/internal/delivery/httperrors"
	"my_tree_research/internal/delivery/middleware"
	"my_tree_research/internal/domain"
)

// List godoc
// @Summary Список людей
// @Tags people
// @Security CookieAuth
// @Produce json
// @Success 200 {array} PersonResponse
// @Failure 401 {object} httperrors.Response
// @Router /private/people [get]
func (h *PersonHandler) List(c *gin.Context) {
	userID := middleware.UserID(c)
	people, err := h.uc.List(c.Request.Context(), userID)
	if err != nil {
		httperrors.Write(c, err, h.logger)
		return
	}
	currentYear := time.Now().Year()
	resp := make([]PersonResponse, 0, len(people))
	for i := range people {
		resp = append(resp, toPersonResponse(&people[i], currentYear))
	}
	c.JSON(http.StatusOK, resp)
}

// Get godoc
// @Summary Человек с событиями
// @Tags people
// @Security CookieAuth
// @Produce json
// @Param id path string true "UUID человека"
// @Success 200 {object} PersonWithEventsResponse
// @Failure 404 {object} httperrors.Response
// @Router /private/people/{id} [get]
func (h *PersonHandler) Get(c *gin.Context) {
	userID := middleware.UserID(c)
	personID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		httperrors.Write(c, domain.ErrInvalidData, h.logger)
		return
	}
	pwe, err := h.uc.Get(c.Request.Context(), userID, personID)
	if err != nil {
		httperrors.Write(c, err, h.logger)
		return
	}
	currentYear := time.Now().Year()
	resp := PersonWithEventsResponse{
		PersonResponse: toPersonResponse(&pwe.Person, currentYear),
		LifeEvents:     pwe.LifeEvents,
	}
	c.JSON(http.StatusOK, resp)
}

// Create godoc
// @Summary Создать человека
// @Tags people
// @Security CookieAuth
// @Accept json
// @Produce json
// @Param request body PersonRequest true "данные человека"
// @Success 201 {object} PersonResponse
// @Failure 400 {object} httperrors.Response
// @Router /private/people [post]
func (h *PersonHandler) Create(c *gin.Context) {
	userID := middleware.UserID(c)

	var req PersonRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httperrors.Write(c, domain.ErrInvalidData, h.logger)
		return
	}

	p := req.toDomain()
	created, err := h.uc.Create(c.Request.Context(), userID, p)
	if err != nil {
		httperrors.Write(c, err, h.logger)
		return
	}

	c.JSON(http.StatusCreated, toPersonResponse(created, time.Now().Year()))
}

// Update godoc
// @Summary Обновить человека
// @Tags people
// @Security CookieAuth
// @Accept json
// @Produce json
// @Param id path string true "UUID человека"
// @Param request body PersonRequest true "данные человека"
// @Success 200 {object} PersonResponse
// @Failure 400 {object} httperrors.Response
// @Failure 404 {object} httperrors.Response
// @Router /private/people/{id} [put]
func (h *PersonHandler) Update(c *gin.Context) {
	userID := middleware.UserID(c)

	personID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		httperrors.Write(c, domain.ErrInvalidData, h.logger)
		return
	}

	var req PersonRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httperrors.Write(c, domain.ErrInvalidData, h.logger)
		return
	}

	p := req.toDomain()
	p.ID = personID
	updated, err := h.uc.Update(c.Request.Context(), userID, p)
	if err != nil {
		httperrors.Write(c, err, h.logger)
		return
	}

	c.JSON(http.StatusOK, toPersonResponse(updated, time.Now().Year()))
}

// Delete godoc
// @Summary Удалить человека
// @Tags people
// @Security CookieAuth
// @Param id path string true "UUID человека"
// @Success 204
// @Failure 404 {object} httperrors.Response
// @Failure 409 {object} httperrors.Response "есть дети / корень"
// @Router /private/people/{id} [delete]
func (h *PersonHandler) Delete(c *gin.Context) {
	userID := middleware.UserID(c)

	personID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		httperrors.Write(c, domain.ErrInvalidData, h.logger)
		return
	}

	if err := h.uc.Delete(c.Request.Context(), userID, personID); err != nil {
		httperrors.Write(c, err, h.logger)
		return
	}

	c.Status(http.StatusNoContent)
}
