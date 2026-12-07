package middleware

import (
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
)

func ZerologMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        start := time.Now()
        c.Next()

        // Log the request after it has been handled
        logger := zerolog.New(os.Stdout).With().
            Str("path", c.Request.URL.Path).
            Str("method", c.Request.Method).
            Int("status", c.Writer.Status()).
            Dur("latency", time.Since(start)).
            Str("ip", c.ClientIP()).
            Logger()

        logger.Info().Msg("request handled")
    }
}

func GetLoggerFromContext(c *gin.Context) *zerolog.Logger {
	logger, ok := c.Get("logger")
	if !ok {
		newLogger := zerolog.New(os.Stdout).With().Timestamp().Logger()
		return &newLogger
	}
	return logger.(*zerolog.Logger)
}
