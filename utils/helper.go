package utils

import (
	"errors"
	AppErr "go-learning/defines"

	"github.com/gin-gonic/gin"
)

func HandleError(c *gin.Context, err error) {
	var appErr *AppErr.AppError

	if errors.As(err, &appErr) {
		c.JSON(appErr.Status, gin.H{
			"success": false,
			"error": gin.H{
				"code":    appErr.Code,
				"message": appErr.Message,
			},
		})
		return
	}

	c.JSON(AppErr.Internal.Status, gin.H{
		"success": false,
		"error": gin.H{
			"code":    AppErr.Internal.Code,
			"message": AppErr.Internal.Message,
		},
	})
}

func SuccessResponse(c *gin.Context, status int, data interface{}) {
	c.JSON(status, gin.H{
		"success": true,
		"data":    data,
	})
}
