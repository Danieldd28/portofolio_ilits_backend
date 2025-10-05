package book

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	appErr "github.com/roxasz/ilits/internal/common/errors"
	"github.com/roxasz/ilits/pkg/clock"
)


type Service interface {
	CreateBook(ctx context.Context, input CreateBookInput) (*Book, error)
	GetBook(ctx context.Context, id string) (*Book, error)
	ListBooks(ctx context.Context, filter ListBooksFilter) ([]Book, error)
	UpdateBook(ctx context.Context, id string, input UpdateBookInput) (*Book, error)
	DeleteBook(ctx context.Context, id string) error
}

type service struct {
	repo  Repository
	clock clock.Clock
}


func NewService(repo Repository, clk clock.Clock) Service {
	return &service{repo: repo, clock: clk}
}

func (s *service) CreateBook(ctx context.Context, input CreateBookInput) (*Book, error) {
	if err := s.validatePayload(input.Title, input.Author, input.Publisher, input.PublishedYear, input.Stock); err != nil {
		return nil, err
	}

	book := &Book{
		Title:         normalize(input.Title),
		Author:        normalize(input.Author),
		Publisher:     normalize(input.Publisher),
		PublishedYear: input.PublishedYear,
		Stock:         input.Stock,
	}

	if err := s.repo.Create(ctx, book); err != nil {
		return nil, err
	}

	return book, nil
}

func (s *service) GetBook(ctx context.Context, id string) (*Book, error) {
	if err := validateID(id); err != nil {
		return nil, err
	}
	return s.repo.GetByID(ctx, id)
}

func (s *service) ListBooks(ctx context.Context, filter ListBooksFilter) ([]Book, error) {
	filter.Search = normalize(filter.Search)
	return s.repo.List(ctx, filter)
}

func (s *service) UpdateBook(ctx context.Context, id string, input UpdateBookInput) (*Book, error) {
	if err := validateID(id); err != nil {
		return nil, err
	}

	if err := s.validatePayload(input.Title, input.Author, input.Publisher, input.PublishedYear, input.Stock); err != nil {
		return nil, err
	}

	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	existing.Title = normalize(input.Title)
	existing.Author = normalize(input.Author)
	existing.Publisher = normalize(input.Publisher)
	existing.PublishedYear = input.PublishedYear
	existing.Stock = input.Stock

	if err := s.repo.Update(ctx, existing); err != nil {
		return nil, err
	}

	return existing, nil
}

func (s *service) DeleteBook(ctx context.Context, id string) error {
	if err := validateID(id); err != nil {
		return err
	}
	return s.repo.Delete(ctx, id)
}

func (s *service) validatePayload(title, author, publisher string, year, stock int) error {
	errors := map[string]string{}
	if normalized := normalize(title); normalized == "" {
		errors["judul"] = "judul wajib diisi"
	} else if len([]rune(normalized)) > 255 {
		errors["judul"] = "judul terlalu panjang (maks 255 karakter)"
	}

	if normalized := normalize(author); normalized == "" {
		errors["penulis"] = "penulis wajib diisi"
	} else if len([]rune(normalized)) > 255 {
		errors["penulis"] = "penulis terlalu panjang (maks 255 karakter)"
	}

	if normalized := normalize(publisher); normalized == "" {
		errors["penerbit"] = "penerbit wajib diisi"
	} else if len([]rune(normalized)) > 255 {
		errors["penerbit"] = "penerbit terlalu panjang (maks 255 karakter)"
	}

	currentYear := s.clock.Now().Year()
	if year < 0 {
		errors["tahun_terbit"] = "tahun terbit tidak boleh negatif"
	} else if year > currentYear+1 {
		errors["tahun_terbit"] = fmt.Sprintf("tahun terbit tidak boleh melebihi %d", currentYear+1)
	}

	if stock < 0 {
		errors["jumlah_stok"] = "jumlah stok tidak boleh negatif"
	}

	if len(errors) > 0 {
		return appErr.NewValidationError(errors)
	}

	return nil
}

func validateID(id string) error {
	id = strings.TrimSpace(id)
	if id == "" {
		return appErr.NewValidationError(map[string]string{"id": "id tidak boleh kosong"})
	}
	if _, err := uuid.Parse(id); err != nil {
		return appErr.NewValidationError(map[string]string{"id": "id tidak valid"})
	}
	return nil
}

func normalize(value string) string {
	return strings.TrimSpace(value)
}
