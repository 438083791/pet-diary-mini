package repository

import (
	"context"

	"pet-diary/internal/model"

	"gorm.io/gorm"
)

type DiaryRepository interface {
	Create(ctx context.Context, diary *model.Diary) error
	GetByID(ctx context.Context, id uint) (*model.Diary, error)
	ListByPet(ctx context.Context, petID uint) ([]model.Diary, error)
	ListLatest(ctx context.Context, limit int) ([]model.Diary, error)
}

type GormDiaryRepository struct {
	db *gorm.DB
}

func NewDiaryRepository(db *gorm.DB) *GormDiaryRepository {
	return &GormDiaryRepository{db: db}
}

func (r *GormDiaryRepository) Create(ctx context.Context, diary *model.Diary) error {
	return r.db.WithContext(ctx).Create(diary).Error
}

func (r *GormDiaryRepository) GetByID(ctx context.Context, id uint) (*model.Diary, error) {
	var diary model.Diary
	err := r.db.WithContext(ctx).
		Preload("Pet").
		Preload("Tags").
		Preload("Images", func(db *gorm.DB) *gorm.DB { return db.Order("sort_order asc") }).
		Preload("Comments", func(db *gorm.DB) *gorm.DB { return db.Order("created_at asc") }).
		Preload("Comments.FromPet").
		First(&diary, id).Error
	if err != nil {
		return nil, err
	}
	return &diary, nil
}

func (r *GormDiaryRepository) ListByPet(ctx context.Context, petID uint) ([]model.Diary, error) {
	var diaries []model.Diary
	err := r.db.WithContext(ctx).
		Where("pet_id = ?", petID).
		Order("published_at desc").
		Find(&diaries).Error
	return diaries, err
}

func (r *GormDiaryRepository) ListLatest(ctx context.Context, limit int) ([]model.Diary, error) {
	var diaries []model.Diary
	err := r.db.WithContext(ctx).
		Preload("Pet").
		Order("published_at desc").
		Limit(limit).
		Find(&diaries).Error
	return diaries, err
}
