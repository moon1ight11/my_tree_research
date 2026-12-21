package photohandler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"my_tree_research/internal/delivery/httperrors"
	"my_tree_research/internal/delivery/middleware"
	"my_tree_research/internal/domain"
)

// Upload godoc
// @Summary Загрузить фото
// @Tags photo
// @Security CookieAuth
// @Accept multipart/form-data
// @Produce json
// @Param id path string true "UUID человека"
// @Param file formData file true "изображение (jpeg/png/webp)"
// @Success 200 {object} map[string]string "photo_path"
// @Failure 400 {object} httperrors.Response
// @Failure 404 {object} httperrors.Response
// @Failure 413 {object} httperrors.Response
// @Router /private/people/{id}/photo [post]
func (h *PhotoHandler) Upload(c *gin.Context) {
	userID := middleware.UserID(c)

	personID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		httperrors.Write(c, domain.ErrInvalidData, h.logger)
		return
	}

	maxBytes := int64(h.cfg.Uploads.MaxSizeMB) * 1024 * 1024
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes)

	file, _, err := c.Request.FormFile("file")
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			c.AbortWithStatusJSON(http.StatusRequestEntityTooLarge,
				httperrors.Response{Error: "файл слишком большой"})
			return
		}
		httperrors.Write(c, domain.ErrInvalidData, h.logger)
		return
	}

	path, err := h.uc.Upload(c.Request.Context(), userID, personID, file)
	if err != nil {
		httperrors.Write(c, err, h.logger)
		return
	}

	c.JSON(http.StatusOK, gin.H{"photo_path": path})
}

// Delete godoc
// @Summary Удалить фото
// @Tags photo
// @Security CookieAuth
// @Param id path string true "UUID человека"
// @Success 204
// @Failure 404 {object} httperrors.Response
// @Router /private/people/{id}/photo [delete]
func (h *PhotoHandler) Delete(c *gin.Context) {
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
