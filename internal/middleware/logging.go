package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
)

func AccessLogger(l zerolog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery
		method := c.Request.Method
		ua := c.Request.UserAgent()
		ip := c.ClientIP()
		rid, _ := c.Get("request_id")

		c.Next()

		status := c.Writer.Status()
		latency := time.Since(start)

		ev := l.Info()
		if status >= 500 {
			ev = l.Error()
		} else if status >= 400 {
			ev = l.Warn()
		}

		ev.Str("request_id", rid.(string)).
			Str("method", method).
			Str("path", path).
			Str("query", raw).
			Int("status", status).
			Str("ip", ip).
			Str("user_agent", ua).
			Dur("latency", latency).
			Msg("http_request")
	}
}
