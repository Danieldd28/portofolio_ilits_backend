package tests

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gavv/httpexpect/v2"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/roxasz/ilits/internal/book"
	"github.com/roxasz/ilits/internal/config"
	"github.com/roxasz/ilits/internal/database"
	httprouter "github.com/roxasz/ilits/internal/http/router"
	"github.com/roxasz/ilits/pkg/clock"
)

func TestBookAPIIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test requires docker")
	}

	ctx := context.Background()

	const (
		dbUser     = "postgres"
		dbPassword = "postgres"
		dbName     = "ilits_test"
	)

	if err := ensureDockerAvailable(ctx); err != nil {
		t.Skipf("docker unavailable: %v", err)
	}

	pgContainer, err := postgres.RunContainer(ctx,
		postgres.WithDatabase(dbName),
		postgres.WithUsername(dbUser),
		postgres.WithPassword(dbPassword),
	)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, pgContainer.Terminate(ctx))
	})

	host, err := pgContainer.Host(ctx)
	require.NoError(t, err)

	port, err := pgContainer.MappedPort(ctx, "5432")
	require.NoError(t, err)

	portNumber, err := strconv.Atoi(port.Port())
	require.NoError(t, err)

	dbCfg := config.DatabaseConfig{
		Host:            host,
		Port:            portNumber,
		User:            dbUser,
		Password:        dbPassword,
		Name:            dbName,
		SSLMode:         "disable",
		TimeZone:        "UTC",
		MaxOpenConns:    5,
		MaxIdleConns:    5,
		ConnMaxLifetime: time.Minute,
		ConnMaxIdleTime: 30 * time.Second,
		DialTimeout:     10 * time.Second,
	}

	cfg := &config.Config{
		App: config.AppConfig{
			Name:    "ilits-api",
			Env:     "test",
			Version: "test",
			Clock:   clock.System(),
		},
		Server: config.ServerConfig{
			Host:           "127.0.0.1",
			Port:           0,
			ReadTimeout:    5 * time.Second,
			WriteTimeout:   5 * time.Second,
			IdleTimeout:    10 * time.Second,
			GracefulPeriod: 5 * time.Second,
			MaxHeaderBytes: 1 << 18,
		},
		Database: dbCfg,
		Security: config.SecurityConfig{
			AllowedOrigins:    []string{"*"},
			AllowedMethods:    []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
			AllowedHeaders:    []string{"Authorization", "Content-Type", "X-Request-ID"},
			ExposedHeaders:    []string{"X-Request-ID"},
			RateLimitRPS:      100,
			RateLimitBurst:    200,
			TrustedProxies:    nil,
			EnforceHTTPS:      false,
			EnableRequestLog:  false,
			EnablePprof:       false,
			EnableCompression: false,
		},
	}

	dbCtx, cancel := context.WithTimeout(ctx, cfg.Database.DialTimeout)
	defer cancel()

	db, err := database.NewPostgresConnection(dbCtx, cfg.Database)
	require.NoError(t, err)
	require.NoError(t, database.AutoMigrate(db))

	repo := book.NewRepository(db)
	svc := book.NewService(repo, cfg.App.Clock)
	handler := book.NewHTTPHandler(svc)

	gin.SetMode(gin.TestMode)
	r := httprouter.New(cfg, httprouter.Dependencies{BookHandler: handler})

	e := httpexpect.WithConfig(httpexpect.Config{
		BaseURL:  "http:
		Reporter: httpexpect.NewRequireReporter(t),
		Printers: []httpexpect.Printer{},
		Client: &http.Client{
			Transport: httpexpect.NewBinder(r),
			Jar:       httpexpect.NewCookieJar(),
			Timeout:   30 * time.Second,
		},
	})

	const (
		initialTitle     = "Cantik Itu Luka"
		initialAuthor    = "Eka Kurniawan"
		initialPublisher = "Gramedia Pustaka Utama"
	)

	bookPayload := map[string]interface{}{
		"judul":        initialTitle,
		"penulis":      initialAuthor,
		"penerbit":     initialPublisher,
		"tahun_terbit": 2002,
		"jumlah_stok":  10,
	}

	var bookID string

	t.Run("create book", func(t *testing.T) {
		resp := e.POST("/api/books").WithJSON(bookPayload).
			Expect().
			Status(http.StatusCreated).
			JSON().Object()

		resp.Value("success").Boolean().IsTrue()

		data := resp.Value("data").Object()
		data.Value("id").String().NotEmpty()
		data.Value("judul").String().IsEqual(initialTitle)
		data.Value("penulis").String().IsEqual(initialAuthor)
		data.Value("jumlah_stok").Number().IsEqual(bookPayload["jumlah_stok"])
		bookID = data.Value("id").String().Raw()
	})

	t.Run("list books", func(t *testing.T) {
		arr := e.GET("/api/books").
			Expect().
			Status(http.StatusOK).
			JSON().Object().Value("data").Array()

		arr.Length().Gt(0)
		arr.First().Object().Value("id").String().IsEqual(bookID)
	})

	t.Run("get book by id", func(t *testing.T) {
		obj := e.GET("/api/books/{id}", bookID).
			Expect().
			Status(http.StatusOK).
			JSON().Object()

		obj.Value("data").Object().Value("id").String().IsEqual(bookID)
	})

	t.Run("update book", func(t *testing.T) {
		const (
			updatedTitle     = "Cantik Itu Luka - Edisi Revisi"
			updatedPublisher = "Gramedia"
		)

		updatePayload := map[string]interface{}{
			"judul":        updatedTitle,
			"penulis":      initialAuthor,
			"penerbit":     updatedPublisher,
			"tahun_terbit": 2005,
			"jumlah_stok":  7,
		}

		obj := e.PUT("/api/books/{id}", bookID).WithJSON(updatePayload).
			Expect().
			Status(http.StatusOK).
			JSON().Object()

		data := obj.Value("data").Object()
		data.Value("judul").String().IsEqual(updatedTitle)
		data.Value("jumlah_stok").Number().IsEqual(updatePayload["jumlah_stok"])
	})

	t.Run("delete book", func(t *testing.T) {
		e.DELETE("/api/books/{id}", bookID).
			Expect().
			Status(http.StatusNoContent)
	})

	t.Run("get deleted book returns not found", func(t *testing.T) {
		resp := e.GET("/api/books/{id}", bookID).
			Expect().
			Status(http.StatusNotFound).
			JSON().Object()

		resp.Value("success").Boolean().IsFalse()
		resp.Value("message").String().IsEqual("data tidak ditemukan")
	})

	t.Run("create book validation error", func(t *testing.T) {
		resp := e.POST("/api/books").WithJSON(map[string]interface{}{
			"judul":        "",
			"penulis":      "",
			"penerbit":     "",
			"tahun_terbit": -1,
			"jumlah_stok":  -5,
		}).
			Expect().
			Status(http.StatusBadRequest).
			JSON().Object()

		resp.Value("success").Boolean().IsFalse()
		resp.Value("message").String().IsEqual("validasi gagal")
		resp.Value("data").Object().Keys().ContainsOnly("judul", "penulis", "penerbit", "tahun_terbit", "jumlah_stok")
	})

	t.Run("update book validation error", func(t *testing.T) {
		resp := e.PUT("/api/books/{id}", bookID).WithJSON(map[string]interface{}{
			"judul":        "",
			"penulis":      "",
			"penerbit":     "",
			"tahun_terbit": 9999,
			"jumlah_stok":  -1,
		}).
			Expect().
			Status(http.StatusBadRequest).
			JSON().Object()

		resp.Value("success").Boolean().IsFalse()
	})

	t.Run("delete book missing id", func(t *testing.T) {
		resp := e.DELETE("/api/books/{id}", " ").
			Expect().
			Status(http.StatusBadRequest).
			JSON().Object()

		resp.Value("success").Boolean().IsFalse()
	})
}

func ensureDockerAvailable(ctx context.Context) error {
	dialer := net.Dialer{Timeout: 2 * time.Second}
	host := os.Getenv("DOCKER_HOST")

	if host == "" {
		return probeUnix(ctx, &dialer, "/var/run/docker.sock")
	}

	if strings.HasPrefix(host, "unix:
		return probeUnix(ctx, &dialer, strings.TrimPrefix(host, "unix:
	}

	if strings.HasPrefix(host, "tcp:
		conn, err := dialer.DialContext(ctx, "tcp", strings.TrimPrefix(host, "tcp:
		if err != nil {
			return err
		}
		return conn.Close()
	}

	return fmt.Errorf("unsupported DOCKER_HOST scheme: %s", host)
}

func probeUnix(ctx context.Context, dialer *net.Dialer, path string) error {
	conn, err := dialer.DialContext(ctx, "unix", path)
	if err != nil {
		return err
	}
	return conn.Close()
}
