package handlers

import (
	"couple-emotion-journal/internal/database"
	"couple-emotion-journal/internal/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type InteractionHandler struct{}

func NewInteractionHandler() *InteractionHandler {
	return &InteractionHandler{}
}

type CommentRequest struct {
	Content string `json:"content" binding:"required"`
}

func (h *InteractionHandler) Like(c *gin.Context) {
	userID := c.GetUint("user_id")
	diaryID, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	var existingLike models.Like
	err := database.DB.Where("diary_id = ? AND user_id = ?", diaryID, userID).First(&existingLike).Error

	if err == nil {
		database.DB.Delete(&existingLike)
		c.JSON(http.StatusOK, gin.H{"liked": false})
		return
	}

	like := models.Like{
		DiaryID: uint(diaryID),
		UserID:  userID,
	}
	database.DB.Create(&like)

	var diary models.Diary
	if err := database.DB.Preload("User").First(&diary, uint(diaryID)).Error; err == nil {
		database.DB.Create(&models.Notification{
			UserID:    diary.UserID,
			Type:      "like",
			Title:     "New Like",
			Content:   "Someone liked your diary",
			RelatedID: uint(diaryID),
		})
	}

	c.JSON(http.StatusOK, gin.H{"liked": true})
}

func (h *InteractionHandler) CreateComment(c *gin.Context) {
	userID := c.GetUint("user_id")
	diaryID, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	var req CommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "validation_error", "message": err.Error()})
		return
	}

	comment := models.Comment{
		DiaryID: uint(diaryID),
		UserID:  userID,
		Content: req.Content,
	}
	database.DB.Create(&comment)

	var diary models.Diary
	if err := database.DB.Preload("User").First(&diary, uint(diaryID)).Error; err == nil {
		database.DB.Create(&models.Notification{
			UserID:    diary.UserID,
			Type:      "comment",
			Title:     "New Comment",
			Content:   "Someone commented on your diary",
			RelatedID: uint(diaryID),
		})
	}

	database.DB.Preload("User").First(&comment, comment.ID)
	c.JSON(http.StatusCreated, comment)
}

func (h *InteractionHandler) ListComments(c *gin.Context) {
	diaryID, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	var comments []models.Comment
	database.DB.Preload("User").Where("diary_id = ?", diaryID).Order("created_at ASC").Find(&comments)

	c.JSON(http.StatusOK, comments)
}
