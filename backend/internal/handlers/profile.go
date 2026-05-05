package handlers

import (
	"couple-emotion-journal/internal/database"
	"couple-emotion-journal/internal/models"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type ProfileHandler struct{}

func NewProfileHandler() *ProfileHandler {
	return &ProfileHandler{}
}

type PairRequest struct {
	InviteCode string `json:"invite_code" binding:"required"`
}

type UpdateProfileRequest struct {
	Nickname        string `json:"nickname"`
	AvatarURL       string `json:"avatar_url"`
	BackgroundURL   string `json:"background_url"`
	BackgroundColor string `json:"background_color"`
}

func (h *ProfileHandler) Get(c *gin.Context) {
	userID := c.GetUint("user_id")

	var user models.User
	if err := database.DB.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not_found", "message": "user not found"})
		return
	}

	c.JSON(http.StatusOK, user)
}

func (h *ProfileHandler) Update(c *gin.Context) {
	userID := c.GetUint("user_id")

	var req UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "validation_error", "message": err.Error()})
		return
	}

	updates := map[string]interface{}{}
	if req.Nickname != "" {
		updates["nickname"] = req.Nickname
	}
	updates["avatar_url"] = req.AvatarURL
	updates["background_url"] = req.BackgroundURL
	updates["background_color"] = req.BackgroundColor

	database.DB.Model(&models.User{}).Where("id = ?", userID).Updates(updates)

	var user models.User
	database.DB.First(&user, userID)
	c.JSON(http.StatusOK, user)
}

func (h *ProfileHandler) Pair(c *gin.Context) {
	userID := c.GetUint("user_id")

	var req PairRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "validation_error", "message": err.Error()})
		return
	}

	var targetUser models.User
	if err := database.DB.Where("invite_code = ?", req.InviteCode).First(&targetUser).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "validation_error", "message": "invalid invite code"})
		return
	}

	if targetUser.PairedWith != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "validation_error", "message": "invite code already used"})
		return
	}

	if targetUser.ID == userID {
		c.JSON(http.StatusBadRequest, gin.H{"error": "validation_error", "message": "cannot pair with yourself"})
		return
	}

	now := time.Now()
	database.DB.Model(&models.User{}).Where("id = ?", userID).Updates(map[string]interface{}{
		"paired_with": targetUser.ID,
		"paired_at":   now,
	})
	database.DB.Model(&models.User{}).Where("id = ?", targetUser.ID).Updates(map[string]interface{}{
		"paired_with": userID,
		"paired_at":   now,
	})

	var user models.User
	database.DB.First(&user, userID)
	c.JSON(http.StatusOK, gin.H{"message": "pairing successful", "user": user})
}
