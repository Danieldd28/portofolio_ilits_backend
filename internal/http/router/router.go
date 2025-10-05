package router

import (
	"fmt"
	"log"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-contrib/gzip"
	"github.com/gin-contrib/pprof"
	"github.com/gin-gonic/gin"

	"github.com/roxasz/ilits/internal/book"
	"github.com/roxasz/ilits/internal/config"
	"github.com/roxasz/ilits/internal/http/middleware"
)


type Dependencies struct {
	BookHandler *book.HTTPHandler
}


func New(cfg *config.Config, deps Dependencies) *gin.Engine {
	r := gin.New()

	if len(cfg.Security.TrustedProxies) > 0 {
		if err := r.SetTrustedProxies(cfg.Security.TrustedProxies); err != nil {
			log.Printf("failed to set trusted proxies: %v", err)
		}
	} else {
		_ = r.SetTrustedProxies(nil)
	}

	if cfg.Security.EnableRequestLog {
		r.Use(gin.LoggerWithFormatter(customFormatter))
	}

	r.Use(gin.Recovery())
	r.Use(middleware.RequestID())
	r.Use(middleware.SecureHeaders())
	r.Use(middleware.EnforceHTTPS(cfg.Security.EnforceHTTPS))

	corsCfg := cors.Config{
		AllowMethods:     cfg.Security.AllowedMethods,
		AllowHeaders:     cfg.Security.AllowedHeaders,
		ExposeHeaders:    cfg.Security.ExposedHeaders,
		AllowCredentials: false,
		MaxAge:           24 * time.Hour,
	}

	if len(cfg.Security.AllowedOrigins) == 1 && cfg.Security.AllowedOrigins[0] == "*" {
		corsCfg.AllowAllOrigins = true
	} else {
		corsCfg.AllowOrigins = cfg.Security.AllowedOrigins
	}

	r.Use(cors.New(corsCfg))

	if cfg.Security.EnableCompression {
		r.Use(gzip.Gzip(gzip.DefaultCompression))
	}

	if cfg.Security.RateLimitRPS > 0 {
		limiter := middleware.NewRateLimiter(cfg.Security.RateLimitRPS, cfg.Security.RateLimitBurst, 5*time.Minute)
		r.Use(limiter.Middleware())
	}

	api := r.Group("/api")
	deps.BookHandler.RegisterRoutes(api)

	if cfg.Security.EnablePprof {
		pprof.Register(r, "")
	}

	return r
}

func customFormatter(param gin.LogFormatterParams) string {
	requestID := "-"
	if param.Keys != nil {
		if v, ok := param.Keys["request_id"]; ok {
			requestID = fmt.Sprint(v)
		}
	}

	return fmt.Sprintf("%s | %3d | %12v | %15s | %-7s %s | %s\n",
		param.TimeStamp.Format(time.RFC3339Nano),
		param.StatusCode,
		param.Latency,
		param.ClientIP,
		param.Method,
		param.Path,
		requestID,
	)
}
