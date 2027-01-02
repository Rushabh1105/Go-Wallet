package handler

import (
	"net/http"
	"os"
	"path/filepath"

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

// Register		    godoc
// @Summary			Register New User
// @Description		Create New User With Default Wallet
// @Tags			Users
// @Accept			json
// @Produce			json
// @Param			request body model.CreateUserRequest true "register user payload"
// @Success			201 {object} model.User
// @Failure			400 {object} errors.AppError
// @Failure			409 {object} errors.AppError
// @Router			/users/register [post]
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

// GetMe			godoc
// @Summary			Get Current User Profile
// @Description		Get profile of the authenticated user
// @Tags			Users
// @Produce			json
// @Security		BearerAuth
// @Success			200 {object} map[string]interface{}
// @Failure			401 {object} errors.AppError
// @Failure			404 {object} errors.AppError
// @Router			/users/me [get]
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

// GetProfile		godoc
// @Summary			Get User Profile
// @Description		Get user profile by user ID
// @Tags			Users
// @Produce			json
// @Param			id path string true "User ID"
// @Success			200 {object} model.User
// @Failure			404 {object} errors.AppError
// @Router			/users/{id} [get]
func (handler *UserHandler) GetProfile(c *gin.Context) {
	id := c.Param("id")

	user, err := handler.svc.GetProfile(c.Request.Context(), id)

	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, user)
}

// UpdateProfile	godoc
// @Summary			Update User Profile
// @Description		Update user full name by user ID
// @Tags			Users
// @Accept			json
// @Produce			json
// @Param			id path string true "User ID"
// @Param			request body model.UpdateUserRequest true "update user payload"
// @Success			200 {object} model.User
// @Failure			400 {object} errors.AppError
// @Failure			404 {object} errors.AppError
// @Router			/users/{id} [put]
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

// Longin			godoc
// @Summary			User Login
// @Description		Authenticate user and return access and refresh tokens
// @Tags			Users
// @Accept			json
// @Produce			json
// @Param			request body model.LoginRequest true "login payload"
// @Success			200 {object} map[string]interface{}
// @Failure			400 {object} errors.AppError
// @Failure			401 {object} errors.AppError
// @Router			/users/login [post]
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

// DeleteMe			godoc
// @Summary			Delete Current User
// @Description		Soft delete the authenticated user account
// @Tags			Users
// @Produce			json
// @Security		BearerAuth
// @Success			200 {object} map[string]interface{}
// @Failure			401 {object} errors.AppError
// @Failure			404 {object} errors.AppError
// @Router			/users/me [delete]
func (handler *UserHandler) DeleteMe(c *gin.Context) {
	id := c.GetString("user_id")

	if err := handler.svc.SoftDelete(c.Request.Context(), id); err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "User deleted successfully",
	})
}

// UpdateAvatar		godoc
// @Summary			Update User Avatar
// @Description		Upload avatar image (JPG, JPEG, PNG, max 2MB) for the authenticated user
// @Tags			Users
// @Accept			multipart/form-data
// @Produce			json
// @Security		BearerAuth
// @Param			avatar formData file true "Avatar image file"
// @Success			200 {object} map[string]interface{}
// @Failure			400 {object} errors.AppError
// @Failure			401 {object} errors.AppError
// @Failure			500 {object} errors.AppError
// @Router			/users/me/avatar [put]
func (handler *UserHandler) UpdateAvatar(c *gin.Context) {
	userID := c.GetString("user_id")

	// get the file from request multipart
	file, err := c.FormFile("avatar")
	
	if err != nil {
		c.Error(customError.NewAppError(
			http.StatusBadRequest,
			"INVALID_FILE",
			"Please upload avatar in supported format",
		))
		return
	}

	// validate file format
	if file.Size > 2*1024*1024 {
		c.Error(customError.NewAppError(
			http.StatusBadRequest,
			"FILE_SIZE_INVALID",
			"Updload the file less than 2 MB",
		))
		return
	}

	// validate file content type
	ext := filepath.Ext(file.Filename)
	if ext != ".jpg" && ext != ".jpeg" && ext != ".png" {
		c.Error(customError.NewAppError(http.StatusBadRequest, "INVALID_FILE", "Invalid file format. Please upload a JPG, JPEG, or PNG image."))
		return
	}

	// save it to folder in server
	// TODO: later use minio to save the file in cloud and use that url
	uploadDir := "./uploads"
	_ = os.MkdirAll(uploadDir, os.ModePerm)

	// rename the file based on userid
	fileName := userID + ext
	dst := filepath.Join(uploadDir, fileName)

	// save the file
	if err := c.SaveUploadedFile(file, dst); err != nil {
		c.Error(customError.ErrInternalServer)
		return
	}

	// update user's avatar
	avatarURL := "/uploads/" + fileName
	if err := handler.svc.UpdateAvatar(c.Request.Context(), userID, avatarURL); err != nil {
		c.Error(customError.ErrInternalServer)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success":    true,
		"message":    "Avatar updated successfully",
		"avatar_url": avatarURL,
	})
}
