package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/roxasz/ilits/internal/book"
	"github.com/roxasz/ilits/internal/config"
	"github.com/roxasz/ilits/internal/database"
	httprouter "github.com/roxasz/ilits/internal/http/router"
	"github.com/roxasz/ilits/pkg/server"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	if cfg.App.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	primaryCtx, cancelPrimary := context.WithTimeout(context.Background(), cfg.Database.DialTimeout)
	defer cancelPrimary()

	db, err := database.NewPostgresConnection(primaryCtx, cfg.Database)
	if err != nil {
		log.Fatalf("database connection: %v", err)
	}
	defer func() {
		if err := database.Close(db); err != nil {
			log.Printf("primary database close: %v", err)
		}
	}()

	readDB := db

	if cfg.SecondaryDatabase != nil {
		secondaryCtx, cancelSecondary := context.WithTimeout(context.Background(), cfg.SecondaryDatabase.DialTimeout)
		defer cancelSecondary()

		secondary, err := database.NewPostgresConnection(secondaryCtx, *cfg.SecondaryDatabase)
		if err != nil {
			log.Fatalf("secondary database connection: %v", err)
		}

		readDB = secondary
		defer func() {
			if err := database.Close(secondary); err != nil {
				log.Printf("secondary database close: %v", err)
			}
		}()
	}

	if err := database.AutoMigrate(db); err != nil {
		log.Fatalf("database migration: %v", err)
	}

	bookRepository := book.NewRepository(db, readDB)
	bookService := book.NewService(bookRepository, cfg.App.Clock)
	bookHandler := book.NewHTTPHandler(bookService)

	r := httprouter.New(cfg, httprouter.Dependencies{BookHandler: bookHandler})

	httpServer := server.New(cfg.Server, r)

	go func() {
		if err := httpServer.Run(); err != nil {
			log.Printf("server stopped: %v", err)
		}
	}()

	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)

	sig := <-sigs
	log.Printf("signal received: %s", sig.String())

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("graceful shutdown failed: %v", err)
	}

	log.Printf("server shutdown completed")
}
