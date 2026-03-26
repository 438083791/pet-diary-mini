package service

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"time"

	"pet-diary/internal/model"
	"pet-diary/internal/repository"
)

type CreateDiaryInput struct {
	PetID     uint
	Title     string
	Content   string
	TagNames  []string
	ImageURLs []string
}

type DiaryService struct {
	diaryRepo repository.DiaryRepository
	tagRepo   repository.TagRepository
	petRepo   repository.PetRepository
}

func NewDiaryService(diaryRepo repository.DiaryRepository, tagRepo repository.TagRepository, petRepo repository.PetRepository) *DiaryService {
	return &DiaryService{diaryRepo: diaryRepo, tagRepo: tagRepo, petRepo: petRepo}
}

func (s *DiaryService) CreateDiary(ctx context.Context, input CreateDiaryInput) (*model.Diary, error) {
	if input.PetID == 0 {
		return nil, errors.New("pet_id is required")
	}
	if _, err := s.petRepo.GetByID(ctx, input.PetID); err != nil {
		return nil, err
	}
	title := strings.TrimSpace(input.Title)
	content := strings.TrimSpace(input.Content)
	if title == "" || content == "" {
		return nil, errors.New("title and content are required")
	}
	if len(title) > 100 {
		return nil, errors.New("title is too long")
	}
	diary := &model.Diary{
		PetID:       input.PetID,
		Title:       title,
		Content:     content,
		PublishedAt: time.Now(),
	}

	for i, url := range input.ImageURLs {
		clean := strings.TrimSpace(url)
		if clean == "" {
			continue
		}
		diary.Images = append(diary.Images, model.DiaryImage{
			ImageURL:  filepath.ToSlash(clean),
			SortOrder: i,
		})
	}

	tags, err := s.tagRepo.FindOrCreateByNames(ctx, deduplicateStrings(input.TagNames))
	if err != nil {
		return nil, err
	}
	diary.Tags = tags

	if err := s.diaryRepo.Create(ctx, diary); err != nil {
		return nil, err
	}
	return s.diaryRepo.GetByID(ctx, diary.ID)
}

func (s *DiaryService) GetDiary(ctx context.Context, id uint) (*model.Diary, error) {
	if id == 0 {
		return nil, errors.New("invalid diary id")
	}
	return s.diaryRepo.GetByID(ctx, id)
}

func (s *DiaryService) ListLatest(ctx context.Context, limit int) ([]model.Diary, error) {
	if limit <= 0 || limit > 50 {
		limit = 10
	}
	return s.diaryRepo.ListLatest(ctx, limit)
}

func (s *DiaryService) ListByPet(ctx context.Context, petID uint) ([]model.Diary, error) {
	if petID == 0 {
		return nil, errors.New("invalid pet id")
	}
	return s.diaryRepo.ListByPet(ctx, petID)
}

func (s *DiaryService) ListByTag(ctx context.Context, tagName string) ([]model.Diary, error) {
	name := strings.TrimSpace(tagName)
	if name == "" {
		return nil, errors.New("tag name is required")
	}
	return s.tagRepo.ListDiaryByTag(ctx, name)
}

func deduplicateStrings(items []string) []string {
	seen := make(map[string]struct{})
	result := make([]string, 0, len(items))
	for _, item := range items {
		clean := strings.TrimSpace(item)
		if clean == "" {
			continue
		}
		if _, ok := seen[clean]; ok {
			continue
		}
		seen[clean] = struct{}{}
		result = append(result, clean)
	}
	return result
}
