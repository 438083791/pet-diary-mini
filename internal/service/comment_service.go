package service

import (
	"context"
	"errors"
	"strings"

	"pet-diary/internal/model"
	"pet-diary/internal/repository"
)

type CommentService struct {
	commentRepo repository.CommentRepository
	diaryRepo   repository.DiaryRepository
	petRepo     repository.PetRepository
}

func NewCommentService(commentRepo repository.CommentRepository, diaryRepo repository.DiaryRepository, petRepo repository.PetRepository) *CommentService {
	return &CommentService{commentRepo: commentRepo, diaryRepo: diaryRepo, petRepo: petRepo}
}

func (s *CommentService) AddComment(ctx context.Context, diaryID, fromPetID uint, content string) (*model.Comment, error) {
	if diaryID == 0 || fromPetID == 0 {
		return nil, errors.New("invalid diary_id or from_pet_id")
	}
	if _, err := s.diaryRepo.GetByID(ctx, diaryID); err != nil {
		return nil, err
	}
	if _, err := s.petRepo.GetByID(ctx, fromPetID); err != nil {
		return nil, err
	}
	content = strings.TrimSpace(content)
	if content == "" {
		return nil, errors.New("comment content is required")
	}
	if len(content) > 500 {
		return nil, errors.New("comment content is too long")
	}
	comment := &model.Comment{
		DiaryID:   diaryID,
		FromPetID: fromPetID,
		Content:   content,
	}
	if err := s.commentRepo.Create(ctx, comment); err != nil {
		return nil, err
	}
	list, err := s.commentRepo.ListByDiaryID(ctx, diaryID)
	if err != nil || len(list) == 0 {
		return comment, err
	}
	return &list[len(list)-1], nil
}
