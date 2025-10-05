package seed

import (
	"context"

	"github.com/roxasz/ilits/internal/book"
	"github.com/roxasz/ilits/pkg/clock"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)


type Options struct {
	Reset bool
}


func Run(ctx context.Context, db *gorm.DB, clk clock.Clock, opts Options) error {
	if opts.Reset {
		if err := resetBooks(ctx, db); err != nil {
			return err
		}
	}

	books := defaultBooks()
	for i := range books {
		ts := clk.Now()
		books[i].CreatedAt = ts
		books[i].UpdatedAt = ts
	}

	if err := db.WithContext(ctx).
		Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "title"}, {Name: "author"}}, DoNothing: true}).
		Create(&books).Error; err != nil {
		return err
	}

	return nil
}

func resetBooks(ctx context.Context, db *gorm.DB) error {
	return db.WithContext(ctx).
		Session(&gorm.Session{AllowGlobalUpdate: true}).
		Delete(&book.Book{}).Error
}

func defaultBooks() []book.Book {
	return []book.Book{
		{
			Title:         "Cantik Itu Luka",
			Author:        "Eka Kurniawan",
			Publisher:     "Gramedia Pustaka Utama",
			PublishedYear: 2002,
			Stock:         10,
		},
		{
			Title:         "Laskar Pelangi",
			Author:        "Andrea Hirata",
			Publisher:     "Bentang Pustaka",
			PublishedYear: 2005,
			Stock:         8,
		},
		{
			Title:         "Bumi Manusia",
			Author:        "Pramoedya Ananta Toer",
			Publisher:     "Hasta Mitra",
			PublishedYear: 1980,
			Stock:         5,
		},
		{
			Title:         "Negeri 5 Menara",
			Author:        "Ahmad Fuadi",
			Publisher:     "Gramedia Pustaka Utama",
			PublishedYear: 2009,
			Stock:         6,
		},
	}
}
