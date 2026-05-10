package user

import (
	AppErr "go-learning/defines"
	"go-learning/utils"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
)

type Handler struct {
	service Service
}

func NewHandler(srv Service) *Handler {
	return &Handler{service: srv}
}

func (h *Handler) UpdateProfile(c *gin.Context) {
	var req UpdateProfileRequest

	// 1. Bind JSON
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Error().Err(err).Str("handler", "UpdateProfile").Str("err", "binding req").Msg("Failed to UpdateProfile")
		utils.HandleError(c, err)
		return
	}

	// 2. Lấy userID từ context (auth middleware)
	userVal, exists := c.Get("user")
	user, ok := userVal.(*utils.UserClaims)
	if !exists || !ok || user.ID <= 0 {
		log.Error().Bool("exists", exists).Bool("ok", ok).Str("path", c.FullPath()).Msg("invalid user context")
		utils.HandleError(c, AppErr.InvalidRequest)
		return
	}
	id := user.ID

	// 3. Call service
	updatedUser, err := h.service.UpdateProfile(c.Request.Context(), id, req)
	if err != nil {
		log.Error().Err(err).Str("handler", "UpdateProfile").Str("err", "user_id not exists").Msg("Failed to UpdateProfile")
		utils.HandleError(c, err)
		return
	}

	// 4. Response
	utils.SuccessResponse(c, http.StatusOK, updatedUser)
}

func (h *Handler) CreateUser(c *gin.Context) {
	var u CreateUserRequest
	if err := c.ShouldBindJSON(&u); err != nil {
		log.Error().Err(err).Str("handler", "register binding req").Msg("Failed to register user")
		utils.HandleError(c, AppErr.InvalidRequest)
		return
	}

	user, err := h.service.Register(&u)

	if err != nil {
		log.Error().Err(err).Str("handler", "register").Msg("failed to register user")
		utils.HandleError(c, err)
		return
	}

	createdUser := &CreateUserResponse{
		ID:        user.ID,
		Email:     user.Email,
		FullName:  user.FullName,
		UserType:  user.UserType,
		Status:    user.Status,
		CreatedAt: user.CreatedAt,
	}

	utils.SuccessResponse(c, http.StatusCreated, createdUser)
}

func (h *Handler) GetProfileByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		log.Error().Err(err).Int("user_id", id).Str("path", c.FullPath()).Msg("Get user profile")
		utils.HandleError(c, err)
		return
	}

	h.getProfile(c, uint(id))
}

func (h *Handler) GetProfile(c *gin.Context) {
	userVal, exists := c.Get("user")
	user, ok := userVal.(*utils.UserClaims)
	if !exists || !ok || user.ID <= 0 {
		log.Error().Bool("exists", exists).Bool("ok", ok).Str("path", c.FullPath()).Msg("invalid user context")
		utils.HandleError(c, AppErr.InvalidRequest)
		return
	}
	id := user.ID
	h.getProfile(c, id)
}

func (h *Handler) getProfile(c *gin.Context, id uint) {
	user, err := h.service.GetProfile(uint(id))
	if err != nil {
		log.Error().Err(err).Uint("user_id", id).Str("path", c.FullPath()).Msg("Get user profile")
		utils.HandleError(c, err)
		return
	}

	resp := &UserProfileResponse{
		ID:          user.ID,
		Avatar:      user.Avatar,
		FullName:    user.FullName,
		Email:       user.Email,
		PhoneNumber: user.PhoneNumber,
		Gender:      user.Gender,
		DOB:         user.DOB,
		Address:     user.Address,
		Title:       user.Title,
		UserType:    user.UserType,
	}

	utils.SuccessResponse(c, http.StatusOK, resp)
}
