package handlers

import (
	"couple-emotion-journal/internal/database"
	"couple-emotion-journal/internal/models"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type AnniversaryHandler struct{}

func NewAnniversaryHandler() *AnniversaryHandler {
	return &AnniversaryHandler{}
}

type AnniversaryRequest struct {
	Name string    `json:"name" binding:"required"`
	Date time.Time `json:"date" binding:"required"`
	Type string    `json:"type" binding:"oneof=yearly once"`
}

func (h *AnniversaryHandler) Create(c *gin.Context) {
	userID := c.GetUint("user_id")

	var req AnniversaryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "validation_error", "message": err.Error()})
		return
	}

	anniversary := models.Anniversary{
		UserID: userID,
		Name:   req.Name,
		Date:   req.Date,
		Type:   req.Type,
	}
	database.DB.Create(&anniversary)

	c.JSON(http.StatusCreated, anniversary)
}

func (h *AnniversaryHandler) List(c *gin.Context) {
	userID := c.GetUint("user_id")

	var anniversaries []models.Anniversary
	database.DB.Where("user_id = ?", userID).Order("date ASC").Find(&anniversaries)

	now := time.Now()
	type AnniversaryResponse struct {
		models.Anniversary
		DaysUntil int `json:"days_until"`
	}

	var result []AnniversaryResponse
	for _, a := range anniversaries {
		nextDate := time.Date(now.Year(), a.Date.Month(), a.Date.Day(), 0, 0, 0, 0, time.UTC)
		if nextDate.Before(now) {
			nextDate = nextDate.AddDate(1, 0, 0)
		}
		days := int(nextDate.Sub(now).Hours() / 24)

		result = append(result, AnniversaryResponse{
			Anniversary: a,
			DaysUntil:   days,
		})
	}

	c.JSON(http.StatusOK, result)
}

func (h *AnniversaryHandler) Update(c *gin.Context) {
	userID := c.GetUint("user_id")
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	var anniversary models.Anniversary
	if err := database.DB.Where("id = ? AND user_id = ?", id, userID).First(&anniversary).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not_found", "message": "anniversary not found"})
		return
	}

	var req AnniversaryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "validation_error", "message": err.Error()})
		return
	}

	database.DB.Model(&anniversary).Updates(map[string]interface{}{
		"name": req.Name,
		"date": req.Date,
		"type": req.Type,
	})

	c.JSON(http.StatusOK, anniversary)
}

func (h *AnniversaryHandler) Delete(c *gin.Context) {
	userID := c.GetUint("user_id")
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	result := database.DB.Where("id = ? AND user_id = ?", id, userID).Delete(&models.Anniversary{})
	if result.Error != nil || result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "not_found", "message": "anniversary not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "anniversary deleted"})
}
