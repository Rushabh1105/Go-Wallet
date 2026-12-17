package handler

import (
	"net/http"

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
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}

	user, err := handler.svc.Register(c.Request.Context(), req)

	if err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	}

	c.JSON(http.StatusCreated, user)
}

func (handler *UserHandler) GetProfile(c *gin.Context) {
	id := c.Param("id")

	user, err := handler.svc.GetProfile(c.Request.Context(), id)

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	}

	c.JSON(http.StatusOK, user)
}

func (handler *UserHandler) UpdateProfile(c *gin.Context) {
	id := c.Param("id")
	var req model.UpdateUserRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}

	user, err := handler.svc.UpdateProfile(c.Request.Context(), id, req)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
	}

	c.JSON(http.StatusOK, user)
}

