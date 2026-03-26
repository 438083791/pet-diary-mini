package service

import (
	"context"
	"errors"
	"strings"

	"pet-diary/internal/model"
	"pet-diary/internal/repository"
)

type PetService struct {
	repo repository.PetRepository
}

func NewPetService(repo repository.PetRepository) *PetService {
	return &PetService{repo: repo}
}

func (s *PetService) ListPets(ctx context.Context) ([]model.Pet, error) {
	return s.repo.List(ctx)
}

func (s *PetService) GetPet(ctx context.Context, id uint) (*model.Pet, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *PetService) CreatePet(ctx context.Context, name, avatarURL, bio string) (*model.Pet, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, errors.New("pet name is required")
	}
	if len(name) > 50 {
		return nil, errors.New("pet name is too long")
	}
	if len(bio) > 255 {
		return nil, errors.New("pet bio is too long")
	}
	pet := &model.Pet{
		Name:      name,
		AvatarURL: strings.TrimSpace(avatarURL),
		Bio:       strings.TrimSpace(bio),
	}
	if err := s.repo.Create(ctx, pet); err != nil {
		return nil, err
	}
	return pet, nil
}
