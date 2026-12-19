package middleware

import (
	"context"
	"uuid"

	"github.com/Rushabh1105/Go-Wallet/monolith/internal/logger"
	"github.com/gin-gonic/gin"
)

func CorrelationId() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		// Read from request header
		corID := ctx.GetHeader("X-Correlation-ID")
		if corID == "" {
			// Generate new id
			corID = uuid.New().String()
		}

		// Set in request context
		c := context.WithValue(ctx.Request.Context(), logger.CorrelationIDKey, corID)
		ctx.Request = ctx.Request.WithContext(c)

		// Set response header
		ctx.Header("X-Correlation-ID", corID)

		// continue
		ctx.Next()
	}
}
