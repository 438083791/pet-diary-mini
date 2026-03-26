package tests

import (
	"os"
	"path/filepath"
	"testing"

	"pet-diary/internal/config"
	"pet-diary/internal/handler"
	"pet-diary/internal/infrastructure/database"
	"pet-diary/internal/repository"
	"pet-diary/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func setupTestApp(t *testing.T) (*gin.Engine, *gorm.DB, config.Config) {
	t.Helper()
	gin.SetMode(gin.TestMode)

	tmpDir := t.TempDir()
	uploadDir := filepath.Join(tmpDir, "uploads")
	tplDir := filepath.Join("..", "web", "templates")

	cfg := config.Config{
		Port:          "8080",
		DBDriver:      "sqlite",
		DatabaseDSN:   "",
		StaticDir:     filepath.Join("..", "web", "static"),
		UploadDir:     uploadDir,
		Environment:   "test",
		AllowUploads:  true,
		MaxImageBytes: 1024 * 1024,
	}

	cwd, _ := os.Getwd()
	_ = cwd

	db, err := database.NewDB(cfg)
	if err != nil {
		t.Fatalf("init db failed: %v", err)
	}

	petRepo := repository.NewPetRepository(db)
	diaryRepo := repository.NewDiaryRepository(db)
	tagRepo := repository.NewTagRepository(db)
	commentRepo := repository.NewCommentRepository(db)

	petService := service.NewPetService(petRepo)
	diaryService := service.NewDiaryService(diaryRepo, tagRepo, petRepo)
	commentService := service.NewCommentService(commentRepo, diaryRepo, petRepo)

	r := gin.New()
	r.Use(gin.Recovery())
	r.Static("/static", cfg.StaticDir)
	_ = os.MkdirAll(cfg.UploadDir, 0o755)
	r.Static("/uploads", cfg.UploadDir)
	r.LoadHTMLGlob(filepath.Join(tplDir, "*.html"))

	webHandler := handler.NewWebHandler(cfg, petService, diaryService, commentService)
	webHandler.RegisterRoutes(r)

	return r, db, cfg
}
