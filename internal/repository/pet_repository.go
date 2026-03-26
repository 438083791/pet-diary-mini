package repository

import (
	"context"

	"pet-diary/internal/model"

	"gorm.io/gorm"
)

type PetRepository interface {
	List(ctx context.Context) ([]model.Pet, error)
	GetByID(ctx context.Context, id uint) (*model.Pet, error)
	Create(ctx context.Context, pet *model.Pet) error
}

type GormPetRepository struct {
	db *gorm.DB
}

func NewPetRepository(db *gorm.DB) *GormPetRepository {
	return &GormPetRepository{db: db}
}

func (r *GormPetRepository) List(ctx context.Context) ([]model.Pet, error) {
	var pets []model.Pet
	err := r.db.WithContext(ctx).Order("created_at desc").Find(&pets).Error
	return pets, err
}

func (r *GormPetRepository) GetByID(ctx context.Context, id uint) (*model.Pet, error) {
	var pet model.Pet
	err := r.db.WithContext(ctx).First(&pet, id).Error
	if err != nil {
		return nil, err
	}
	return &pet, nil
}

func (r *GormPetRepository) Create(ctx context.Context, pet *model.Pet) error {
	return r.db.WithContext(ctx).Create(pet).Error
}
