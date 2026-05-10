package user

import (
	"github.com/gin-gonic/gin"
)

func InitRouter(rg *gin.RouterGroup, h *Handler, authMiddleware gin.HandlerFunc) {
	userGroup := rg.Group("/users")

	userGroup.POST("/", h.CreateUser)

	userGroup.Use(authMiddleware)
	userGroup.GET("/me", h.GetProfile)
	userGroup.GET("/profile/:id", h.GetProfileByID)
	userGroup.PUT("/me", h.UpdateProfile)
}
