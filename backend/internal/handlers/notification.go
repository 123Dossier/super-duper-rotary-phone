package handlers

import (
	"couple-emotion-journal/internal/database"
	"couple-emotion-journal/internal/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

type NotificationHandler struct{}

func NewNotificationHandler() *NotificationHandler {
	return &NotificationHandler{}
}

func (h *NotificationHandler) List(c *gin.Context) {
	userID := c.GetUint("user_id")

	var notifications []models.Notification
	database.DB.Where("user_id = ?", userID).Order("created_at DESC").Find(&notifications)

	c.JSON(http.StatusOK, notifications)
}

func (h *NotificationHandler) MarkRead(c *gin.Context) {
	userID := c.GetUint("user_id")

	database.DB.Model(&models.Notification{}).Where("user_id = ?", userID).Update("is_read", true)

	c.JSON(http.StatusOK, gin.H{"message": "notifications marked as read"})
}
