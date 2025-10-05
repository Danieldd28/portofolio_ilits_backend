package book

import (
	"context"
	"errors"
	"testing"
	"time"

	appErr "github.com/roxasz/ilits/internal/common/errors"
	"github.com/roxasz/ilits/pkg/clock"
)

type stubRepo struct {
	books   map[string]*Book
	saveErr error
}

func newStubRepo() *stubRepo {
	return &stubRepo{books: make(map[string]*Book)}
}

func (s *stubRepo) Create(_ context.Context, book *Book) error {
	if s.saveErr != nil {
		return s.saveErr
	}
	s.books[book.ID] = book
	return nil
}

func (s *stubRepo) GetByID(_ context.Context, id string) (*Book, error) {
	if book, ok := s.books[id]; ok {
		return book, nil
	}
	return nil, appErr.ErrNotFound
}

func (s *stubRepo) List(_ context.Context, _ ListBooksFilter) ([]Book, error) {
	result := make([]Book, 0, len(s.books))
	for _, book := range s.books {
		result = append(result, *book)
	}
	return result, nil
}

func (s *stubRepo) Update(_ context.Context, book *Book) error {
	if s.saveErr != nil {
		return s.saveErr
	}
	s.books[book.ID] = book
	return nil
}

func (s *stubRepo) Delete(_ context.Context, id string) error {
	if _, ok := s.books[id]; !ok {
		return appErr.ErrNotFound
	}
	delete(s.books, id)
	return nil
}

type fixedClock struct{}

func (fixedClock) Now() time.Time {
	return time.Date(2025, time.October, 5, 0, 0, 0, 0, time.UTC)
}

func (fixedClock) Since(t time.Time) time.Duration {
	return time.Since(t)
}

func TestCreateBookSuccess(t *testing.T) {
	repo := newStubRepo()
	svc := NewService(repo, fixedClock{})

	input := CreateBookInput{
		Title:         "Cantik Itu Luka",
		Author:        "Eka Kurniawan",
		Publisher:     "Gramedia Pustaka Utama",
		PublishedYear: 2015,
		Stock:         10,
	}

	book, err := svc.CreateBook(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if book.Title != input.Title {
		t.Errorf("expected title %q, got %q", input.Title, book.Title)
	}

	if len(repo.books) != 1 {
		t.Fatalf("expected 1 book stored, got %d", len(repo.books))
	}
}

func TestCreateBookInvalidYear(t *testing.T) {
	repo := newStubRepo()
	svc := NewService(repo, fixedClock{})

	input := CreateBookInput{
		Title:         "Masa Depan",
		Author:        "John Doe",
		Publisher:     "Futura",
		PublishedYear: 9999,
		Stock:         1,
	}

	_, err := svc.CreateBook(context.Background(), input)
	if err == nil {
		t.Fatal("expected validation error")
	}

	if !appErr.IsValidation(err) {
		t.Fatalf("expected validation error, got %v", err)
	}

	details, ok := appErr.ValidationDetails(err)
	if !ok {
		t.Fatal("expected validation details")
	}

	if details["tahun_terbit"] == "" {
		t.Errorf("expected tahun_terbit validation message")
	}
}

func TestDeleteBookNotFound(t *testing.T) {
	repo := newStubRepo()
	svc := NewService(repo, clock.System())

	err := svc.DeleteBook(context.Background(), "invalid")
	if err == nil {
		t.Fatal("expected error for empty id")
	}

	if !appErr.IsValidation(err) {
		t.Fatalf("expected validation error, got %v", err)
	}

	err = svc.DeleteBook(context.Background(), "00000000-0000-0000-0000-000000000000")
	if !errors.Is(err, appErr.ErrNotFound) {
		t.Fatalf("expected not found error, got %v", err)
	}
}
