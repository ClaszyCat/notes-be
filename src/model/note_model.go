package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Note struct {
	ID        uuid.UUID  `gorm:"primaryKey;not null" json:"id"`
	Title     string     `gorm:"not null;size:200" json:"title"`
	Body      string     `gorm:"not null;type:text" json:"body"`
	ImageURL  *string    `gorm:"type:text" json:"image_url"`
	OwnerID   uuid.UUID  `gorm:"not null;index" json:"owner_id"`
	Owner     User       `gorm:"foreignKey:OwnerID;references:ID" json:"owner"`
	CreatedAt time.Time  `gorm:"autoCreateTime:milli" json:"created_at"`
	UpdatedAt time.Time  `gorm:"autoCreateTime:milli;autoUpdateTime:milli" json:"updated_at"`
	DeletedAt *time.Time `gorm:"index" json:"-"`
}

func (note *Note) BeforeCreate(_ *gorm.DB) error {
	note.ID = uuid.New() // Generate UUID before create
	return nil
}
