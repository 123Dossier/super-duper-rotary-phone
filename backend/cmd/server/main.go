package main

import (
	"couple-emotion-journal/internal/config"
	"couple-emotion-journal/internal/database"
	"couple-emotion-journal/internal/handlers"
	"couple-emotion-journal/internal/middleware"
	"couple-emotion-journal/internal/models"
	"couple-emotion-journal/internal/ws"
	"log"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()
	log.Printf("Starting server: %s", cfg.String())

	if err := database.Init(cfg); err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer database.Close()

	if err := database.AutoMigrate(
		&models.User{},
		&models.Diary{},
		&models.Photo{},
		&models.Comment{},
		&models.Like{},
		&models.Notification{},
		&models.Anniversary{},
	); err != nil {
		log.Fatalf("Failed to auto migrate: %v", err)
	}

	go ws.DefaultHub.Run()

	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	r.Static("/uploads", cfg.StoragePath)

	auth := middleware.AuthMiddleware(cfg)

	authHandler := handlers.NewAuthHandler(cfg)
	r.POST("/api/auth/register", authHandler.Register)
	r.POST("/api/auth/login", authHandler.Login)

	api := r.Group("/api")
	api.Use(auth)

	diaryHandler := handlers.NewDiaryHandler()
	api.POST("/diaries", diaryHandler.Create)
	api.GET("/diaries", diaryHandler.List)
	api.GET("/diaries/:id", diaryHandler.Get)
	api.PUT("/diaries/:id", diaryHandler.Update)
	api.DELETE("/diaries/:id", diaryHandler.Delete)

	interactHandler := handlers.NewInteractionHandler()
	api.POST("/diaries/:id/like", interactHandler.Like)
	api.POST("/diaries/:id/comments", interactHandler.CreateComment)
	api.GET("/diaries/:id/comments", interactHandler.ListComments)

	notifHandler := handlers.NewNotificationHandler()
	api.GET("/notifications", notifHandler.List)
	api.PUT("/notifications/read", notifHandler.MarkRead)

	anniversaryHandler := handlers.NewAnniversaryHandler()
	api.POST("/anniversaries", anniversaryHandler.Create)
	api.GET("/anniversaries", anniversaryHandler.List)
	api.PUT("/anniversaries/:id", anniversaryHandler.Update)
	api.DELETE("/anniversaries/:id", anniversaryHandler.Delete)

	emotionHandler := handlers.NewEmotionHandler()
	api.GET("/emotions/calendar", emotionHandler.Calendar)
	api.GET("/emotions/trend", emotionHandler.Trend)

	uploadHandler := handlers.NewUploadHandler(cfg)
	api.POST("/upload/image", uploadHandler.UploadImage)

	profileHandler := handlers.NewProfileHandler()
	api.GET("/profile", profileHandler.Get)
	api.PUT("/profile", profileHandler.Update)
	api.POST("/profile/pair", profileHandler.Pair)

	wsHandler := handlers.NewWSHandler(ws.DefaultHub)
	r.GET("/ws", auth, wsHandler.HandleWS)

	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
