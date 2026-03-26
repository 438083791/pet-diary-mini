package handler

import (
	"crypto/rand"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"pet-diary/internal/config"
	"pet-diary/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type WebHandler struct {
	cfg            config.Config
	petService     *service.PetService
	diaryService   *service.DiaryService
	commentService *service.CommentService
}

func NewWebHandler(cfg config.Config, petService *service.PetService, diaryService *service.DiaryService, commentService *service.CommentService) *WebHandler {
	return &WebHandler{cfg: cfg, petService: petService, diaryService: diaryService, commentService: commentService}
}

func (h *WebHandler) RegisterRoutes(r *gin.Engine) {
	r.GET("/", h.Home)
	r.GET("/pets/:id", h.PetHome)
	r.POST("/pets", h.CreatePet)
	r.GET("/pets/:id/diaries/new", h.NewDiaryPage)
	r.POST("/pets/:id/diaries", h.CreateDiary)
	r.GET("/diaries/:id", h.DiaryDetail)
	r.POST("/diaries/:id/comments", h.CreateComment)
	r.GET("/tags/:name", h.ListByTag)
}

func (h *WebHandler) Home(c *gin.Context) {
	pets, err := h.petService.ListPets(c.Request.Context())
	if err != nil {
		h.renderHome(c, "查询宠物列表失败")
		return
	}
	diaries, err := h.diaryService.ListLatest(c.Request.Context(), 10)
	if err != nil {
		h.renderHome(c, "查询最新日记失败")
		return
	}
	c.HTML(http.StatusOK, "home.html", HomeViewData{Title: "宠物日记", Pets: pets, Diaries: diaries})
}

func (h *WebHandler) CreatePet(c *gin.Context) {
	name := c.PostForm("name")
	avatarURL := c.PostForm("avatar_url")
	bio := c.PostForm("bio")
	pet, err := h.petService.CreatePet(c.Request.Context(), name, avatarURL, bio)
	if err != nil {
		h.renderHome(c, "创建宠物失败: "+err.Error())
		return
	}
	c.Redirect(http.StatusSeeOther, "/pets/"+strconv.FormatUint(uint64(pet.ID), 10))
}

func (h *WebHandler) PetHome(c *gin.Context) {
	petID, err := parseUintParam(c.Param("id"))
	if err != nil {
		c.String(http.StatusBadRequest, "invalid pet id")
		return
	}
	pet, err := h.petService.GetPet(c.Request.Context(), petID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.String(http.StatusNotFound, "pet not found")
			return
		}
		c.String(http.StatusInternalServerError, "failed to load pet")
		return
	}
	diaries, err := h.diaryService.ListByPet(c.Request.Context(), petID)
	if err != nil {
		c.String(http.StatusInternalServerError, "failed to load diaries")
		return
	}
	c.HTML(http.StatusOK, "pet_home.html", PetViewData{Title: pet.Name + " 的主页", Pet: pet, Diaries: diaries})
}

func (h *WebHandler) NewDiaryPage(c *gin.Context) {
	petID, err := parseUintParam(c.Param("id"))
	if err != nil {
		c.String(http.StatusBadRequest, "invalid pet id")
		return
	}
	pet, err := h.petService.GetPet(c.Request.Context(), petID)
	if err != nil {
		c.String(http.StatusNotFound, "pet not found")
		return
	}
	c.HTML(http.StatusOK, "diary_new.html", DiaryFormViewData{Title: "发布日记", Pet: pet})
}

func (h *WebHandler) CreateDiary(c *gin.Context) {
	petID, err := parseUintParam(c.Param("id"))
	if err != nil {
		c.String(http.StatusBadRequest, "invalid pet id")
		return
	}
	tags := strings.Split(c.PostForm("tags"), ",")
	imageURLs, uploadErr := h.handleUploadFiles(c)
	if uploadErr != nil {
		c.String(http.StatusBadRequest, uploadErr.Error())
		return
	}
	diary, err := h.diaryService.CreateDiary(c.Request.Context(), service.CreateDiaryInput{
		PetID:     petID,
		Title:     c.PostForm("title"),
		Content:   c.PostForm("content"),
		TagNames:  tags,
		ImageURLs: imageURLs,
	})
	if err != nil {
		c.String(http.StatusBadRequest, "failed to create diary: "+err.Error())
		return
	}
	c.Redirect(http.StatusSeeOther, "/diaries/"+strconv.FormatUint(uint64(diary.ID), 10))
}

func (h *WebHandler) DiaryDetail(c *gin.Context) {
	diaryID, err := parseUintParam(c.Param("id"))
	if err != nil {
		c.String(http.StatusBadRequest, "invalid diary id")
		return
	}
	diary, err := h.diaryService.GetDiary(c.Request.Context(), diaryID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.String(http.StatusNotFound, "diary not found")
			return
		}
		c.String(http.StatusInternalServerError, "failed to load diary")
		return
	}
	pets, _ := h.petService.ListPets(c.Request.Context())
	c.HTML(http.StatusOK, "diary_detail.html", DiaryDetailViewData{Title: diary.Title, Diary: diary, Pets: pets})
}

func (h *WebHandler) CreateComment(c *gin.Context) {
	diaryID, err := parseUintParam(c.Param("id"))
	if err != nil {
		c.String(http.StatusBadRequest, "invalid diary id")
		return
	}
	fromPetID, err := strconv.ParseUint(c.PostForm("from_pet_id"), 10, 64)
	if err != nil {
		c.String(http.StatusBadRequest, "invalid from_pet_id")
		return
	}
	_, err = h.commentService.AddComment(c.Request.Context(), diaryID, uint(fromPetID), c.PostForm("content"))
	if err != nil {
		c.String(http.StatusBadRequest, "failed to create comment: "+err.Error())
		return
	}
	c.Redirect(http.StatusSeeOther, "/diaries/"+strconv.FormatUint(uint64(diaryID), 10))
}

func (h *WebHandler) ListByTag(c *gin.Context) {
	name := c.Param("name")
	diaries, err := h.diaryService.ListByTag(c.Request.Context(), name)
	if err != nil {
		c.String(http.StatusBadRequest, err.Error())
		return
	}
	pets, _ := h.petService.ListPets(c.Request.Context())
	c.HTML(http.StatusOK, "home.html", HomeViewData{Title: "标签: " + name, Pets: pets, Diaries: diaries})
}

func (h *WebHandler) renderHome(c *gin.Context, errMsg string) {
	pets, _ := h.petService.ListPets(c.Request.Context())
	diaries, _ := h.diaryService.ListLatest(c.Request.Context(), 10)
	c.HTML(http.StatusOK, "home.html", HomeViewData{Title: "宠物日记", Pets: pets, Diaries: diaries, Error: errMsg})
}

func parseUintParam(raw string) (uint, error) {
	id, err := strconv.ParseUint(raw, 10, 64)
	if err != nil {
		return 0, err
	}
	return uint(id), nil
}

func (h *WebHandler) handleUploadFiles(c *gin.Context) ([]string, error) {
	if !h.cfg.AllowUploads {
		return nil, nil
	}
	form, err := c.MultipartForm()
	if err != nil {
		return nil, nil
	}
	files := form.File["images"]
	if len(files) == 0 {
		return nil, nil
	}
	if err := os.MkdirAll(h.cfg.UploadDir, 0o755); err != nil {
		return nil, fmt.Errorf("failed to prepare upload dir")
	}
	allowed := map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".gif": true, ".webp": true}
	result := make([]string, 0, len(files))
	for _, file := range files {
		if file.Size > h.cfg.MaxImageBytes {
			return nil, fmt.Errorf("file %s too large", file.Filename)
		}
		ext := strings.ToLower(filepath.Ext(file.Filename))
		if !allowed[ext] {
			return nil, fmt.Errorf("file %s type is not allowed", file.Filename)
		}
		safeName := fmt.Sprintf("%d_%s%s", time.Now().UnixNano(), randomString(6), ext)
		dst := filepath.Join(h.cfg.UploadDir, safeName)
		if err := c.SaveUploadedFile(file, dst); err != nil {
			return nil, fmt.Errorf("failed to upload %s", file.Filename)
		}
		result = append(result, "/uploads/"+safeName)
	}
	return result, nil
}

func randomString(length int) string {
	const letters = "abcdefghijklmnopqrstuvwxyz0123456789"
	buffer := make([]byte, length)
	_, err := rand.Read(buffer)
	if err != nil {
		return "fallback"
	}
	for i := range buffer {
		buffer[i] = letters[int(buffer[i])%len(letters)]
	}
	return string(buffer)
}
