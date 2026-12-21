package userhandler

import (
	"net/http"

	"my_tree_research/internal/delivery/httperrors"
	"my_tree_research/internal/delivery/middleware"
	"my_tree_research/internal/domain"

	"github.com/gin-gonic/gin"
)

// Register godoc
// @Summary Регистрация
// @Description Создаёт пользователя, ставит cookie access_token.
// @Tags auth
// @Accept json
// @Produce json
// @Param request body AuthRequest true "email + password"
// @Success 201 {object} map[string]string "access_token"
// @Failure 400 {object} httperrors.Response
// @Failure 409 {object} httperrors.Response
// @Router /public/auth/register [post]
func (h *UserHandler) Register(c *gin.Context) {
	var req AuthRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httperrors.Write(c, domain.ErrInvalidData, h.logger)
		return
	}

	user, err := h.uc.Register(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		httperrors.Write(c, err, h.logger)
		return
	}

	token, err := h.jwt.Generate(user.ID)
	if err != nil {
		httperrors.Write(c, err, h.logger)
		return
	}

	h.setAuthCookie(c, token)
	c.JSON(http.StatusCreated, gin.H{"access_token": token})
}

// Login godoc
// @Summary Вход
// @Description Проверяет email/password, ставит cookie access_token.
// @Tags auth
// @Accept json
// @Produce json
// @Param request body AuthRequest true "email + password"
// @Success 200 {object} map[string]string "access_token"
// @Failure 400 {object} httperrors.Response
// @Failure 401 {object} httperrors.Response
// @Router /public/auth/login [post]
func (h *UserHandler) Login(c *gin.Context) {
	var req AuthRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httperrors.Write(c, domain.ErrInvalidData, h.logger)
		return
	}

	user, err := h.uc.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		httperrors.Write(c, err, h.logger)
		return
	}

	token, err := h.jwt.Generate(user.ID)
	if err != nil {
		httperrors.Write(c, err, h.logger)
		return
	}

	h.setAuthCookie(c, token)
	c.JSON(http.StatusOK, gin.H{"access_token": token})
}

// Logout godoc
// @Summary Выход
// @Description Очищает cookie access_token.
// @Tags auth
// @Security CookieAuth
// @Success 204
// @Router /private/auth/logout [post]
func (h *UserHandler) Logout(c *gin.Context) {
	h.clearAuthCookie(c)
	c.Status(http.StatusNoContent)
}

// Me godoc
// @Summary Текущий пользователь
// @Description Возвращает user_id и root_person_id (корень дерева).
// @Tags auth
// @Security CookieAuth
// @Produce json
// @Success 200 {object} MeResponse
// @Failure 401 {object} httperr.Response
// @Router /private/me [get]
func (h *UserHandler) Me(c *gin.Context) {
	userID := middleware.UserID(c)

	user, err := h.uc.Me(c.Request.Context(), userID)
	if err != nil {
		httperrors.Write(c, err, h.logger)
		return
	}

	resp := MeResponse{
		UserID: user.ID.String(),
	}
	if user.RootPersonID != nil {
		s := user.RootPersonID.String()
		resp.RootPersonID = &s
	}

	c.JSON(http.StatusOK, resp)
}
