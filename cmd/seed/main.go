package main

import (
	"context"
	"flag"
	"fmt"
	"log"

	"github.com/roxasz/ilits/internal/config"
	"github.com/roxasz/ilits/internal/database"
	"github.com/roxasz/ilits/internal/seed"
	"github.com/roxasz/ilits/pkg/clock"
)

func main() {
	var reset bool
	flag.BoolVar(&reset, "reset", false, "truncate existing data before seeding")
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	ctx := context.Background()

	if err := seedDatabase(ctx, "primary", cfg.Database, cfg.App.Clock, reset); err != nil {
		log.Fatalf("seed primary: %v", err)
	}

	if cfg.SecondaryDatabase != nil {
		if err := seedDatabase(ctx, "secondary", *cfg.SecondaryDatabase, cfg.App.Clock, reset); err != nil {
			log.Fatalf("seed secondary: %v", err)
		}
	}
}

func seedDatabase(ctx context.Context, label string, dbCfg config.DatabaseConfig, clk clock.Clock, reset bool) error {
	log.Printf("seeding %s database", label)

	dialCtx, cancel := context.WithTimeout(ctx, dbCfg.DialTimeout)
	defer cancel()

	db, err := database.NewPostgresConnection(dialCtx, dbCfg)
	if err != nil {
		return fmt.Errorf("connect %s: %w", label, err)
	}
	defer func() {
		if closeErr := database.Close(db); closeErr != nil {
			log.Printf("close %s database: %v", label, closeErr)
		}
	}()

	if err := database.AutoMigrate(db); err != nil {
		return fmt.Errorf("migrate %s: %w", label, err)
	}

	if err := seed.Run(ctx, db, clk, seed.Options{Reset: reset}); err != nil {
		return fmt.Errorf("seed %s: %w", label, err)
	}

	log.Printf("seeding %s database done", label)
	return nil
}
