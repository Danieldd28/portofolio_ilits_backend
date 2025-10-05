package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const requestIDHeader = "X-Request-ID"


func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		reqID := c.GetHeader(requestIDHeader)
		if reqID == "" {
			reqID = uuid.NewString()
		}

		c.Set("request_id", reqID)
		c.Writer.Header().Set(requestIDHeader, reqID)

		c.Next()
	}
}


func SecureHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		recorder := c.Writer.Header()
		recorder.Set("X-Content-Type-Options", "nosniff")
		recorder.Set("X-Frame-Options", "DENY")
		recorder.Set("X-XSS-Protection", "1; mode=block")
		recorder.Set("Referrer-Policy", "no-referrer-when-downgrade")
		recorder.Set("Permissions-Policy", "geolocation=(), microphone=(), camera=()")
		recorder.Set("Cache-Control", "no-store")
		recorder.Set("Pragma", "no-cache")

		if c.Request.TLS == nil {
			recorder.Add("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'; form-action 'none'")
		}

		c.Next()
	}
}


func EnforceHTTPS(enabled bool) gin.HandlerFunc {
	if !enabled {
		return func(c *gin.Context) {
			c.Next()
		}
	}

	return func(c *gin.Context) {
		if c.Request.TLS == nil {
			url := *c.Request.URL
			url.Scheme = "https"
			url.Host = c.Request.Host
			c.Redirect(http.StatusPermanentRedirect, url.String())
			c.Abort()
			return
		}
		c.Next()
	}
}
