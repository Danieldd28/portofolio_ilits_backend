package book

import (
	"context"
	"fmt"
	"strings"

	appErr "github.com/roxasz/ilits/internal/common/errors"

	"gorm.io/gorm"
)


type Repository interface {
	Create(ctx context.Context, book *Book) error
	GetByID(ctx context.Context, id string) (*Book, error)
	List(ctx context.Context, filter ListBooksFilter) ([]Book, error)
	Update(ctx context.Context, book *Book) error
	Delete(ctx context.Context, id string) error
}

type repository struct {
	writeDB *gorm.DB
	readDB  *gorm.DB
}


func NewRepository(writeDB *gorm.DB, replica ...*gorm.DB) Repository {
	repo := &repository{writeDB: writeDB, readDB: writeDB}
	if len(replica) > 0 && replica[0] != nil {
		repo.readDB = replica[0]
	}
	return repo
}

func (r *repository) Create(ctx context.Context, book *Book) error {
	if err := r.writeDB.WithContext(ctx).Create(book).Error; err != nil {
		return fmt.Errorf("create book: %w", err)
	}
	return nil
}

func (r *repository) GetByID(ctx context.Context, id string) (*Book, error) {
	var result Book
	if err := r.readDB.WithContext(ctx).First(&result, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, appErr.ErrNotFound
		}
		return nil, fmt.Errorf("find book: %w", err)
	}
	return &result, nil
}

func (r *repository) List(ctx context.Context, filter ListBooksFilter) ([]Book, error) {
	query := r.readDB.WithContext(ctx).Model(&Book{})

	if filter.Search != "" {
		term := strings.ToLower(strings.TrimSpace(filter.Search))
		pattern := fmt.Sprintf("%%%s%%", term)
		query = query.Where("LOWER(title) LIKE ? OR LOWER(author) LIKE ?", pattern, pattern)
	}

	limit := filter.Limit
	if limit <= 0 || limit > 100 {
		limit = 50
	}

	offset := filter.Offset
	if offset < 0 {
		offset = 0
	}

	var books []Book
	if err := query.Order("created_at DESC").Limit(limit).Offset(offset).Find(&books).Error; err != nil {
		return nil, fmt.Errorf("list books: %w", err)
	}

	return books, nil
}

func (r *repository) Update(ctx context.Context, book *Book) error {
	if err := r.writeDB.WithContext(ctx).Save(book).Error; err != nil {
		return fmt.Errorf("update book: %w", err)
	}
	return nil
}

func (r *repository) Delete(ctx context.Context, id string) error {
	result := r.writeDB.WithContext(ctx).Delete(&Book{}, "id = ?", id)
	if result.Error != nil {
		return fmt.Errorf("delete book: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return appErr.ErrNotFound
	}
	return nil
}
