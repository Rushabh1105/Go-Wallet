package middleware

import (
	"net/http"

	custommError "github.com/Rushabh1105/Go-Wallet/monolith/internal/errors"
	"github.com/Rushabh1105/Go-Wallet/monolith/internal/logger"
	"github.com/gin-gonic/gin"
)

func ErrorHandler() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		// next handler
		ctx.Next()

		// check if any error occured
		if len(ctx.Errors) > 0 {
			err := ctx.Errors.Last().Err

			// Check if error is one of our custom errors
			if appErr, ok := err.(*custommError.AppError); ok {
				logger.Warn(ctx.Request.Context(), "Client error occured",
					"code", appErr.Code,
					"message", appErr.Message,
					"status", appErr.StatusCode)

				ctx.JSON(appErr.StatusCode, gin.H{
					"success": false,
					"error":   appErr,
				})
				return
			}

			// if error is not cover from our custom AppErr
			logger.Error(ctx.Request.Context(), "Unhandled error occured", err.Error())
			ctx.JSON(
				http.StatusInternalServerError,
				gin.H{
					"success": false,
					"error":   custommError.ErrInternalServer,
				},
			)
		}
	}
}
