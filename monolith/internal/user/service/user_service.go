package service

import (
	"context"
	"net/http"
	"time"

	"github.com/Rushabh1105/Go-Wallet/monolith/internal/auth"
	customError "github.com/Rushabh1105/Go-Wallet/monolith/internal/errors"
	"github.com/Rushabh1105/Go-Wallet/monolith/internal/user/model"
	"github.com/Rushabh1105/Go-Wallet/monolith/internal/user/repository"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type UserService interface {
	Register(ctx context.Context, req model.CreateUserRequest) (*model.User, error)
	UpdateProfile(ctx context.Context, id string, req model.UpdateUserRequest) (*model.User, error)
	GetProfile(ctx context.Context, id string) (*model.User, error)
	Login(ctx context.Context, req model.LoginRequest) (*model.LoginResponse, error)
}

type userService struct {
	repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) UserService {
	return &userService{repo: repo}
}

func (service *userService) Register(ctx context.Context, req model.CreateUserRequest) (*model.User, error) {
	existing, _ := service.repo.FindByEmail(ctx, req.Email)
	if existing != nil {
		// Return custom error
		return nil, customError.NewAppError(
			http.StatusConflict,
			"EMAIL_ALREADY_REGISTERED",
			"this email is already registered",
		)
	}

	// Hash the password with bcrypt
	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, customError.ErrInternalServer
	}

	// Create user model
	user := &model.User{
		ID:           uuid.New().String(),
		FullName:     req.FullName,
		Email:        req.Email,
		PasswordHash: string(hashedBytes),
	}

	if err := service.repo.Create(ctx, user); err != nil {
		return nil, customError.ErrInternalServer
	}

	return service.repo.FindByID(ctx, user.ID)
}

func (service *userService) UpdateProfile(ctx context.Context, id string, req model.UpdateUserRequest) (*model.User, error) {
	user, err := service.repo.FindByID(ctx, id)
	if err != nil {
		return nil, customError.NewAppError(
			http.StatusNotFound,
			"USER_NOT_FOUND",
			"User with given id not found",
		)
	}

	user.FullName = req.FullName

	if err := service.repo.Update(ctx, user); err != nil {
		return nil, customError.ErrInternalServer
	}

	return service.repo.FindByID(ctx, user.ID)
}

func (service *userService) GetProfile(ctx context.Context, id string) (*model.User, error) {
	user, err := service.repo.FindByID(ctx, id)

	if err != nil {
		return nil, customError.NewAppError(
			http.StatusNotFound,
			"USER_NOT_FOUND",
			"User with given id not found",
		)
	}

	return user, nil
}

func (service *userService) Login(ctx context.Context, req model.LoginRequest) (*model.LoginResponse, error) {
	// Find by email
	user, err := service.repo.FindByEmail(ctx, req.Email)
	if err != nil {
		return nil, customError.NewAppError(
			http.StatusUnauthorized,
			"INVALID_CREDENTIALS",
			"Wrong email or password",
		)
	}

	// Verify hashed password
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, customError.NewAppError(
			http.StatusUnauthorized,
			"INVALID_CREDENTIALS",
			"Wrong email or password",
		)
	}

	// Generate access_token 15 minutes
	accessToken, err := auth.GenerateToken(user.ID, user.Email, 15*time.Minute)
	if err != nil {
		return nil, customError.ErrInternalServer
	}

	// Generate refresh_token 7 days
	refreshToken, err := auth.GenerateToken(user.ID, user.Email, 7*14*time.Hour)
	if err != nil {
		return nil, customError.ErrInternalServer
	}

	return &model.LoginResponse{
		AccessToken: accessToken,
		RefreshToken: refreshToken,
	}, nil
}
