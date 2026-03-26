package repository

import (
	"context"
	"strings"

	"pet-diary/internal/model"

	"gorm.io/gorm"
)

type TagRepository interface {
	FindOrCreateByNames(ctx context.Context, names []string) ([]model.Tag, error)
	ListByDiaryID(ctx context.Context, diaryID uint) ([]model.Tag, error)
	ListDiaryByTag(ctx context.Context, tagName string) ([]model.Diary, error)
}

type GormTagRepository struct {
	db *gorm.DB
}

func NewTagRepository(db *gorm.DB) *GormTagRepository {
	return &GormTagRepository{db: db}
}

func (r *GormTagRepository) FindOrCreateByNames(ctx context.Context, names []string) ([]model.Tag, error) {
	var result []model.Tag
	for _, n := range names {
		name := strings.TrimSpace(n)
		if name == "" {
			continue
		}
		tag := model.Tag{Name: name}
		err := r.db.WithContext(ctx).Where("name = ?", name).FirstOrCreate(&tag).Error
		if err != nil {
			return nil, err
		}
		result = append(result, tag)
	}
	return result, nil
}

func (r *GormTagRepository) ListByDiaryID(ctx context.Context, diaryID uint) ([]model.Tag, error) {
	var tags []model.Tag
	err := r.db.WithContext(ctx).
		Table("tags").
		Joins("join diary_tags on diary_tags.tag_id = tags.id").
		Where("diary_tags.diary_id = ?", diaryID).
		Find(&tags).Error
	return tags, err
}

func (r *GormTagRepository) ListDiaryByTag(ctx context.Context, tagName string) ([]model.Diary, error) {
	var diaries []model.Diary
	err := r.db.WithContext(ctx).
		Table("diaries").
		Joins("join diary_tags on diary_tags.diary_id = diaries.id").
		Joins("join tags on tags.id = diary_tags.tag_id").
		Where("tags.name = ?", tagName).
		Order("diaries.published_at desc").
		Find(&diaries).Error
	return diaries, err
}
