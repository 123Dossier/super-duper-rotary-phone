package handlers

import (
	"couple-emotion-journal/internal/config"
	"fmt"
	"net/http"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type UploadHandler struct {
	cfg *config.Config
}

func NewUploadHandler(cfg *config.Config) *UploadHandler {
	return &UploadHandler{cfg: cfg}
}

func (h *UploadHandler) UploadImage(c *gin.Context) {
	file, err := c.FormFile("image")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "validation_error", "message": "missing image file"})
		return
	}

	ext := filepath.Ext(file.Filename)
	allowed := h.cfg.AllowedImageTypes()
	if !allowed[ext] {
		c.JSON(http.StatusBadRequest, gin.H{"error": "validation_error", "message": "unsupported image type"})
		return
	}

	if file.Size > h.cfg.MaxUploadSize() {
		c.JSON(http.StatusBadRequest, gin.H{"error": "validation_error", "message": "file too large, max 10MB"})
		return
	}

	filename := fmt.Sprintf("%s%s", uuid.New().String(), ext)
	path := h.cfg.StoragePath + "/" + filename

	if err := c.SaveUploadedFile(file, path); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error", "message": "failed to save file"})
		return
	}

	url := "/uploads/" + filename
	c.JSON(http.StatusOK, gin.H{"url": url})
}
