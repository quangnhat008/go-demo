package middleware

import (
	AppErr "go-learning/defines"
	"go-learning/utils"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
)

func AuthMiddleware(tm *utils.TokenManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. Lấy Authorization header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			log.Error().Str("handler", "AuthMiddleware").Str("err", "MissingAuthHeader").Msg("Authorization failed")
			utils.HandleError(c, AppErr.MissingAuthHeader)
			c.Abort()
			return
		}

		// 2. Extract Bearer token
		tokenStr, err := utils.ExtractBearerToken(authHeader)
		if err != nil {
			log.Error().Str("handler", "AuthMiddleware").Str("err", "InvalidToken").Msg("Authorization failed")
			utils.HandleError(c, AppErr.InvalidToken)
			c.Abort()
			return
		}

		// 3. Verify token
		claims, err := tm.VerifyToken(tokenStr)
		if err != nil {
			log.Error().Str("handler", "AuthMiddleware").Str("err", "InvalidToken").Msg("Authorization failed")
			utils.HandleError(c, AppErr.InvalidToken)
			c.Abort()
			return
		}

		// 4. Gắn user vào context
		c.Set("user", claims)

		// 5. Cho request đi tiếp
		c.Next()
	}
}

func RequireRole(role string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userRaw, _ := c.Get("user")
		user := userRaw.(*utils.UserClaims)

		if user.Role != role {
			c.AbortWithStatusJSON(403, gin.H{"error": "forbidden"})
			return
		}

		c.Next()
	}
}
