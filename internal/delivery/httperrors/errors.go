package httperrors

import (
	"errors"
	"my_tree_research/internal/domain"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Response — тело ошибки (ТЗ §7.1).
type Response struct {
	Error string `json:"error"`
}

// Write отправляет ошибку клиенту с маппингом доменных ошибок в HTTP-статусы.
// Внутренние ошибки (500) логируются, клиенту отдаётся общее сообщение.
func Write(c *gin.Context, err error, logger interface {
	Error(msg string, kv ...any)
	Warn(msg string, kv ...any)
}) {
	status, msg := mapError(err)

	// Логируем: 5xx — ERROR, 4xx — WARN
	if status >= 500 {
		logger.Error("request error", "status", status, "err", err.Error())
	} else {
		logger.Warn("request error", "status", status, "err", err.Error())
	}

	c.AbortWithStatusJSON(status, Response{Error: msg})
}

func mapError(err error) (int, string) {
	switch {
	case errors.Is(err, domain.ErrUnauthorized):
		return http.StatusUnauthorized, "неверный email или пароль"
	case errors.Is(err, domain.ErrNotFound):
		return http.StatusNotFound, "не найдено"
	case errors.Is(err, domain.ErrAlreadyExists):
		return http.StatusConflict, "уже существует"
	case errors.Is(err, domain.ErrHasChildren):
		return http.StatusConflict, "Нельзя удалить: есть дети"
	case errors.Is(err, domain.ErrIsRoot):
		return http.StatusConflict, "Нельзя удалить корень дерева"
	case errors.Is(err, domain.ErrCycle):
		return http.StatusBadRequest, "Цикл в родословной"
	case errors.Is(err, domain.ErrInvalidData):
		return http.StatusBadRequest, err.Error()
	case errors.Is(err, domain.ErrFKViolation):
		return http.StatusBadRequest, "Связанная сущность не найдена"
	case errors.Is(err, domain.ErrCheckViolation):
		return http.StatusBadRequest, "Некорректные данные"
	default:
		return http.StatusInternalServerError, "internal error"
	}
}
