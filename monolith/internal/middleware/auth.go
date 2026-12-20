package middleware

import (
	"net/http"
	"strings"

	"github.com/Rushabh1105/Go-Wallet/monolith/internal/auth"
	customError "github.com/Rushabh1105/Go-Wallet/monolith/internal/errors"
	"github.com/gin-gonic/gin"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		authHeader:= ctx.GetHeader("Authorization")

		if authHeader == "" {
			ctx.Error(customError.NewAppError(
				http.StatusUnauthorized,
				"MISSING_TOKEN",
				"Auth token is missing",
			))
			ctx.Abort()
			return 
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			ctx.Error(customError.NewAppError(
				http.StatusUnauthorized,
				"INVALID_TOKEN",
				"Auth token is invalid, should be Bearer token",
			))
			ctx.Abort()
			return 
		}

		tokenString := parts[1]

		claims, err := auth.ValidateToken(tokenString)
		if err != nil {
			ctx.Error(customError.NewAppError(
				http.StatusUnauthorized,
				"INVALID_TOKEN",
				"Auth token is invalid or expired",
			))
			ctx.Abort()
			return 
		}

		// save to context
		ctx.Set("user_id", claims.UserId)
		ctx.Set("email", claims.Email)

		ctx.Next()
	} 
}