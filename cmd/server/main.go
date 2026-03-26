package main

import (
	"log"
	"os"

	"pet-diary/internal/config"
	"pet-diary/internal/handler"
	"pet-diary/internal/infrastructure/database"
	"pet-diary/internal/repository"
	"pet-diary/internal/service"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	db, err := database.NewDB(cfg)
	if err != nil {
		log.Fatalf("init db failed: %v", err)
	}

	petRepo := repository.NewPetRepository(db)
	diaryRepo := repository.NewDiaryRepository(db)
	tagRepo := repository.NewTagRepository(db)
	commentRepo := repository.NewCommentRepository(db)

	petService := service.NewPetService(petRepo)
	diaryService := service.NewDiaryService(diaryRepo, tagRepo, petRepo)
	commentService := service.NewCommentService(commentRepo, diaryRepo, petRepo)

	if cfg.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())

	r.Static("/static", cfg.StaticDir)
	_ = os.MkdirAll(cfg.UploadDir, 0o755)
	r.Static("/uploads", cfg.UploadDir)
	r.LoadHTMLGlob("web/templates/*.html")

	webHandler := handler.NewWebHandler(cfg, petService, diaryService, commentService)
	webHandler.RegisterRoutes(r)

	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("server run failed: %v", err)
	}
}
