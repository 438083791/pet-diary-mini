package service

import (
	"context"
	"errors"
	"testing"

	"pet-diary/internal/model"
)

type fakePetRepo struct {
	pets []model.Pet
	err  error
}

func (f *fakePetRepo) List(ctx context.Context) ([]model.Pet, error) {
	return f.pets, f.err
}

func (f *fakePetRepo) GetByID(ctx context.Context, id uint) (*model.Pet, error) {
	for _, p := range f.pets {
		if p.ID == id {
			pet := p
			return &pet, nil
		}
	}
	return nil, errors.New("not found")
}

func (f *fakePetRepo) Create(ctx context.Context, pet *model.Pet) error {
	if f.err != nil {
		return f.err
	}
	pet.ID = uint(len(f.pets) + 1)
	f.pets = append(f.pets, *pet)
	return nil
}

func TestCreatePet_Validation(t *testing.T) {
	repo := &fakePetRepo{}
	svc := NewPetService(repo)

	_, err := svc.CreatePet(context.Background(), "", "", "")
	if err == nil {
		t.Fatalf("expected validation error")
	}
}

func TestCreatePet_Success(t *testing.T) {
	repo := &fakePetRepo{}
	svc := NewPetService(repo)

	pet, err := svc.CreatePet(context.Background(), "Buddy", "", "Lovely")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if pet.ID == 0 {
		t.Fatalf("expected generated ID")
	}
}
