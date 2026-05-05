package handlers

import (
	"couple-emotion-journal/internal/database"
	"couple-emotion-journal/internal/models"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type DiaryHandler struct{}

func NewDiaryHandler() *DiaryHandler {
	return &DiaryHandler{}
}

type CreateDiaryRequest struct {
	Title      string    `json:"title" binding:"required"`
	Content    string    `json:"content"`
	Visibility string    `json:"visibility" binding:"required,oneof=private partner shared"`
	Emotion    string    `json:"emotion"`
	PostDate   time.Time `json:"post_date"`
	Photos     []string  `json:"photos"`
}

func (h *DiaryHandler) Create(c *gin.Context) {
	userID := c.GetUint("user_id")

	var req CreateDiaryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "validation_error", "message": err.Error()})
		return
	}

	if req.PostDate.IsZero() {
		req.PostDate = time.Now()
	}

	diary := models.Diary{
		UserID:     userID,
		Title:      req.Title,
		Content:    req.Content,
		Visibility: req.Visibility,
		Emotion:    req.Emotion,
		PostDate:   req.PostDate,
	}

	if err := database.DB.Create(&diary).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error", "message": "failed to create diary"})
		return
	}

	for i, url := range req.Photos {
		database.DB.Create(&models.Photo{
			DiaryID: diary.ID,
			URL:     url,
			Order:   i,
		})
	}

	c.JSON(http.StatusCreated, diary)
}

func (h *DiaryHandler) List(c *gin.Context) {
	userID := c.GetUint("user_id")

	var user models.User
	database.DB.First(&user, userID)

	query := database.DB.Preload("Photos").Preload("User").Where(
		"(user_id = ? AND visibility IN ('private', 'partner', 'shared'))", userID,
	)

	if user.PairedWith != nil {
		query = query.Or(
			"user_id = ? AND visibility IN ('partner', 'shared')", *user.PairedWith,
		)
	}

	var diaries []models.Diary
	if err := query.Order("post_date DESC").Find(&diaries).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error", "message": "failed to list diaries"})
		return
	}

	c.JSON(http.StatusOK, diaries)
}

func (h *DiaryHandler) Get(c *gin.Context) {
	userID := c.GetUint("user_id")
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	var user models.User
	database.DB.First(&user, userID)

	var diary models.Diary
	query := database.DB.Preload("Photos").Preload("User").Preload("Comments.User").Preload("Likes.User").Where("id = ?", id)

	query = query.Where(
		"(user_id = ? AND visibility IN ('private', 'partner', 'shared'))", userID,
	)

	if user.PairedWith != nil {
		query = query.Or("user_id = ? AND visibility IN ('partner', 'shared')", *user.PairedWith)
	}

	if err := query.First(&diary).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not_found", "message": "diary not found"})
		return
	}

	var likeCount int64
	database.DB.Model(&models.Like{}).Where("diary_id = ?", diary.ID).Count(&likeCount)
	diary.LikeCount = int(likeCount)

	var userLikeCount int64
	database.DB.Model(&models.Like{}).Where("diary_id = ? AND user_id = ?", diary.ID, userID).Count(&userLikeCount)
	diary.IsLiked = userLikeCount > 0

	c.JSON(http.StatusOK, diary)
}

func (h *DiaryHandler) Update(c *gin.Context) {
	userID := c.GetUint("user_id")
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	var diary models.Diary
	if err := database.DB.Where("id = ? AND user_id = ?", id, userID).First(&diary).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not_found", "message": "diary not found"})
		return
	}

	var req CreateDiaryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "validation_error", "message": err.Error()})
		return
	}

	updates := map[string]interface{}{
		"title":      req.Title,
		"content":    req.Content,
		"visibility": req.Visibility,
		"emotion":    req.Emotion,
	}
	if !req.PostDate.IsZero() {
		updates["post_date"] = req.PostDate
	}

	database.DB.Model(&diary).Updates(updates)
	c.JSON(http.StatusOK, diary)
}

func (h *DiaryHandler) Delete(c *gin.Context) {
	userID := c.GetUint("user_id")
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	result := database.DB.Where("id = ? AND user_id = ?", id, userID).Delete(&models.Diary{})
	if result.Error != nil || result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "not_found", "message": "diary not found"})
		return
	}

	database.DB.Where("diary_id = ?", id).Delete(&models.Photo{})
	database.DB.Where("diary_id = ?", id).Delete(&models.Comment{})
	database.DB.Where("diary_id = ?", id).Delete(&models.Like{})

	c.JSON(http.StatusOK, gin.H{"message": "diary deleted"})
}
