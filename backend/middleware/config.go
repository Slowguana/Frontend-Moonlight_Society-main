package middleware

import (
	"backend/api/utils"

	"github.com/gin-gonic/gin"
)

func ConfigMiddleware(config utils.Config) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		ctx.Set("config", config)

		ctx.Next()
	}
}
