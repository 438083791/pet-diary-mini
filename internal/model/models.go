package model

import "time"

type Pet struct {
	ID        uint      `gorm:"primaryKey"`
	Name      string    `gorm:"size:50;not null"`
	AvatarURL string    `gorm:"size:255"`
	Bio       string    `gorm:"size:255"`
	CreatedAt time.Time
	UpdatedAt time.Time
	Diaries   []Diary
}

type Diary struct {
	ID          uint      `gorm:"primaryKey"`
	PetID       uint      `gorm:"not null;index"`
	Title       string    `gorm:"size:100;not null"`
	Content     string    `gorm:"type:text;not null"`
	PublishedAt time.Time `gorm:"index"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
	Pet         Pet
	Tags        []Tag        `gorm:"many2many:diary_tags"`
	Images      []DiaryImage `gorm:"constraint:OnDelete:CASCADE"`
	Comments    []Comment    `gorm:"constraint:OnDelete:CASCADE"`
}

type Tag struct {
	ID        uint      `gorm:"primaryKey"`
	Name      string    `gorm:"size:30;not null;uniqueIndex"`
	CreatedAt time.Time
}

type DiaryTag struct {
	DiaryID uint `gorm:"primaryKey"`
	TagID   uint `gorm:"primaryKey"`
}

type DiaryImage struct {
	ID        uint      `gorm:"primaryKey"`
	DiaryID   uint      `gorm:"not null;index"`
	ImageURL  string    `gorm:"size:255;not null"`
	SortOrder int       `gorm:"not null;default:0"`
	CreatedAt time.Time
}

type Comment struct {
	ID        uint      `gorm:"primaryKey"`
	DiaryID   uint      `gorm:"not null;index"`
	FromPetID uint      `gorm:"not null;index"`
	Content   string    `gorm:"size:500;not null"`
	CreatedAt time.Time
	FromPet   Pet `gorm:"foreignKey:FromPetID"`
}
