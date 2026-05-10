package auth

import (
	"github.com/gin-gonic/gin"
)

func InitRouter(rg *gin.RouterGroup, h *Handler) {
	group := rg.Group("/auth")
	group.POST("/login", h.Login)
}
