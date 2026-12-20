package handler

import (
	"net/http"

	customError "github.com/Rushabh1105/Go-Wallet/monolith/internal/errors"
	"github.com/Rushabh1105/Go-Wallet/monolith/internal/user/model"
	"github.com/Rushabh1105/Go-Wallet/monolith/internal/user/service"
	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	svc service.UserService
}

func NewUserHandler(svc service.UserService) *UserHandler {
	return &UserHandler{svc: svc}
}

func (handler *UserHandler) Register(c *gin.Context) {
	var req model.CreateUserRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		// Register the error input to gin.context
		c.Error(customError.NewAppError(
			http.StatusBadRequest,
			"INVALID_USER_REQUEST",
			err.Error(),
		))
		return
	}

	user, err := handler.svc.Register(c.Request.Context(), req)

	if err != nil {
		// Register the error to middleware
		c.Error(err)
		return
	}

	c.JSON(http.StatusCreated, user)
}

func (handler *UserHandler) GetMe(c *gin.Context) {
	id := c.GetString("user_id")

	user, err := handler.svc.GetProfile(c.Request.Context(), id)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    user,
	})
}

func (handler *UserHandler) GetProfile(c *gin.Context) {
	id := c.Param("id")

	user, err := handler.svc.GetProfile(c.Request.Context(), id)

	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, user)
}

func (handler *UserHandler) UpdateProfile(c *gin.Context) {
	id := c.Param("id")
	var req model.UpdateUserRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(customError.NewAppError(
			http.StatusBadRequest,
			"INVALID_USER_REQUEST",
			err.Error(),
		))
		return
	}

	user, err := handler.svc.UpdateProfile(c.Request.Context(), id, req)

	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, user)
}

func (handler *UserHandler) Longin(c *gin.Context) {
	var req model.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(customError.NewAppError(
			http.StatusBadRequest,
			"INVALID_INPUT",
			err.Error(),
		))
	}

	resp, err := handler.svc.Login(c.Request.Context(), req)
	if err != nil {
		c.Error(customError.ErrUnauthorized)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": resp,
	})
}
