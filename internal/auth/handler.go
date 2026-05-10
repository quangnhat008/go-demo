package auth

import (
	AppErr "go-learning/defines"
	"go-learning/utils"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
)

type Handler struct {
	srv Service
}

func NewHandler(srv Service) *Handler {
	return &Handler{srv: srv}
}

func (h *Handler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Error().Str("username", req.Email).Err(err).Str("handler", "Login binding req").Msg("Failed to login user")
		utils.HandleError(c, AppErr.InvalidRequest)
		return
	}

	user, err := h.srv.Login(req)
	if err != nil {
		log.Error().Err(err).Str("handler", "Login action").Msg("Failed to login user")
		utils.HandleError(c, err)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, user)
}
