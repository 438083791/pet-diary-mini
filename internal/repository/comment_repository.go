package repository

import (
	"context"

	"pet-diary/internal/model"

	"gorm.io/gorm"
)

type CommentRepository interface {
	Create(ctx context.Context, comment *model.Comment) error
	ListByDiaryID(ctx context.Context, diaryID uint) ([]model.Comment, error)
}

type GormCommentRepository struct {
	db *gorm.DB
}

func NewCommentRepository(db *gorm.DB) *GormCommentRepository {
	return &GormCommentRepository{db: db}
}

func (r *GormCommentRepository) Create(ctx context.Context, comment *model.Comment) error {
	return r.db.WithContext(ctx).Create(comment).Error
}

func (r *GormCommentRepository) ListByDiaryID(ctx context.Context, diaryID uint) ([]model.Comment, error) {
	var comments []model.Comment
	err := r.db.WithContext(ctx).
		Where("diary_id = ?", diaryID).
		Preload("FromPet").
		Order("created_at asc").
		Find(&comments).Error
	return comments, err
}
