package userhandler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func (h *UserHandler) setAuthCookie(c *gin.Context, token string) {
	maxAge := int(h.jwt.TTL().Seconds())
	secure := h.cfg.Server.Mode == "production"

	c.SetSameSite(http.SameSiteStrictMode)
	c.SetCookie(
		h.cfg.JWT.CookieName,
		token,
		maxAge,
		"/",
		"",
		secure,
		true,
	)
}

func (h *UserHandler) clearAuthCookie(c *gin.Context) {
	secure := h.cfg.Server.Mode == "production"

	c.SetSameSite(http.SameSiteStrictMode)
	c.SetCookie(
		h.cfg.JWT.CookieName,
		"",
		-1,
		"/",
		"",
		secure,
		true,
	)
}
