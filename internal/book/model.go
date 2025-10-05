package book

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)


type Book struct {
	ID            string    `json:"id" gorm:"type:uuid;primaryKey"`
	Title         string    `json:"judul" gorm:"column:title;type:varchar(255);not null;index:idx_books_title_author,unique"`
	Author        string    `json:"penulis" gorm:"column:author;type:varchar(255);not null;index:idx_books_title_author,unique"`
	Publisher     string    `json:"penerbit" gorm:"column:publisher;type:varchar(255);not null"`
	PublishedYear int       `json:"tahun_terbit" gorm:"column:published_year;not null"`
	Stock         int       `json:"jumlah_stok" gorm:"column:stock;not null"`
	CreatedAt     time.Time `json:"created_at" gorm:"column:created_at;autoCreateTime"`
	UpdatedAt     time.Time `json:"updated_at" gorm:"column:updated_at;autoUpdateTime"`
}


func (b *Book) BeforeCreate(_ *gorm.DB) error {
	if b.ID == "" {
		b.ID = uuid.NewString()
	}
	return nil
}


func (Book) TableName() string {
	return "books"
}
