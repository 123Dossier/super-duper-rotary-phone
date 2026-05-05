package handlers

import (
	"couple-emotion-journal/internal/database"
	"couple-emotion-journal/internal/models"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type EmotionHandler struct{}

func NewEmotionHandler() *EmotionHandler {
	return &EmotionHandler{}
}

type EmotionDay struct {
	Date    string `json:"date"`
	Emotion string `json:"emotion"`
}

type EmotionTrend struct {
	Date  string `json:"date"`
	Score int    `json:"score"`
}

func emotionToScore(emotion string) int {
	scores := map[string]int{
		"excited": 5,
		"happy":   4,
		"calm":    3,
		"miss":    2,
		"sad":     1,
		"angry":   0,
	}
	if s, ok := scores[emotion]; ok {
		return s
	}
	return 3
}

func (h *EmotionHandler) Calendar(c *gin.Context) {
	userID := c.GetUint("user_id")

	year := c.DefaultQuery("year", time.Now().Format("2006"))
	month := c.DefaultQuery("month", time.Now().Format("01"))

	startDate, _ := time.Parse("2006-01", year+"-"+month)
	endDate := startDate.AddDate(0, 1, 0)

	var user models.User
	database.DB.First(&user, userID)

	var diaries []models.Diary
	query := database.DB.Where("user_id = ? AND emotion != '' AND post_date >= ? AND post_date < ?", userID, startDate, endDate)

	if user.PairedWith != nil {
		query = query.Or("user_id = ? AND emotion != '' AND visibility IN ('partner', 'shared') AND post_date >= ? AND post_date < ?", *user.PairedWith, startDate, endDate)
	}

	query.Find(&diaries)

	var days []EmotionDay
	for _, d := range diaries {
		days = append(days, EmotionDay{
			Date:    d.PostDate.Format("2006-01-02"),
			Emotion: d.Emotion,
		})
	}

	c.JSON(http.StatusOK, gin.H{"year": year, "month": month, "days": days})
}

func (h *EmotionHandler) Trend(c *gin.Context) {
	userID := c.GetUint("user_id")

	days := 30
	endDate := time.Now()
	startDate := endDate.AddDate(0, 0, -days)

	var user models.User
	database.DB.First(&user, userID)

	var diaries []models.Diary
	query := database.DB.Where("user_id = ? AND emotion != '' AND post_date >= ?", userID, startDate)

	if user.PairedWith != nil {
		query = query.Or("user_id = ? AND emotion != '' AND visibility IN ('partner', 'shared') AND post_date >= ?", *user.PairedWith, startDate)
	}

	query.Order("post_date ASC").Find(&diaries)

	dailyScores := map[string][]int{}
	for _, d := range diaries {
		key := d.PostDate.Format("2006-01-02")
		dailyScores[key] = append(dailyScores[key], emotionToScore(d.Emotion))
	}

	var trend []EmotionTrend
	for date, scores := range dailyScores {
		sum := 0
		for _, s := range scores {
			sum += s
		}
		trend = append(trend, EmotionTrend{
			Date:  date,
			Score: sum / len(scores),
		})
	}

	c.JSON(http.StatusOK, trend)
}
