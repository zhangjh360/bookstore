package models

import (
	"time"

	"gorm.io/gorm"
)

type Book struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	Title       string         `gorm:"not null" json:"title"`
	Author      string         `gorm:"not null" json:"author"`
	ISBN        string         `gorm:"uniqueIndex" json:"isbn"`
	Publisher   string         `json:"publisher"`
	PublishDate string         `json:"publish_date"`
	Pages       int            `json:"pages"`
	Price       float64        `gorm:"not null" json:"price"`
	Stock       int            `gorm:"not null;default:0" json:"stock"`
	Description string         `gorm:"type:text" json:"description"`
	Cover       string         `json:"cover"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`

	Categories []Category `gorm:"many2many:book_categories;" json:"categories,omitempty"`
}

func (Book) TableName() string {
	return "books"
}
