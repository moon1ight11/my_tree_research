package middleware

import (
	"my_tree_research/internal/delivery/httperrors"
	"my_tree_research/internal/domain"
	"my_tree_research/pkg/jwt"
	"my_tree_research/pkg/logger"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const ContextUserIDKey = "user_id"

func Auth(jwtMgr *jwt.JWTManager, cookieName string, log logger.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := c.Cookie(cookieName)
		if err != nil || token == "" {
			httperrors.Write(c, domain.ErrUnauthorized, log)
			return
		}

		userID, err := jwtMgr.Parse(token)
		if err != nil {
			httperrors.Write(c, domain.ErrUnauthorized, log)
			return
		}

		c.Set(ContextUserIDKey, userID)
		c.Next()
	}
}

func UserID(c *gin.Context) uuid.UUID {
	v, ok := c.Get(ContextUserIDKey)
	if !ok {
		return uuid.Nil
	}
	uid, _ := v.(uuid.UUID)
	return uid
}
