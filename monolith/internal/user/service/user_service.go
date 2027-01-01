package service

import (
	"context"
	"database/sql"
	"net/http"
	"time"

	"github.com/Rushabh1105/Go-Wallet/monolith/internal/auth"
	customError "github.com/Rushabh1105/Go-Wallet/monolith/internal/errors"
	userModel "github.com/Rushabh1105/Go-Wallet/monolith/internal/user/model"
	userRepository "github.com/Rushabh1105/Go-Wallet/monolith/internal/user/repository"
	walletModel "github.com/Rushabh1105/Go-Wallet/monolith/internal/wallet/model"
	walletRepository "github.com/Rushabh1105/Go-Wallet/monolith/internal/wallet/repository"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type UserService interface {
	Register(ctx context.Context, req userModel.CreateUserRequest) (*userModel.User, error)
	UpdateProfile(ctx context.Context, id string, req userModel.UpdateUserRequest) (*userModel.User, error)
	GetProfile(ctx context.Context, id string) (*userModel.User, error)
	Login(ctx context.Context, req userModel.LoginRequest) (*userModel.LoginResponse, error)
	UpdateAvatar(ctx context.Context, id string, path string) error
	SoftDelete(ctx context.Context, id string) error
}

type userService struct {
	db         *sql.DB
	userRepo   userRepository.UserRepository
	walletRepo walletRepository.WalletRepository
}

func NewUserService(db *sql.DB, userRepo userRepository.UserRepository, walletRepo walletRepository.WalletRepository) UserService {
	return &userService{
		db:         db,
		userRepo:   userRepo,
		walletRepo: walletRepo,
	}
}

func (service *userService) Register(ctx context.Context, req userModel.CreateUserRequest) (*userModel.User, error) {
	existing, _ := service.userRepo.FindByEmail(ctx, req.Email)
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

	// Create user userModel
	user := &userModel.User{
		ID:           uuid.New().String(),
		FullName:     req.FullName,
		Email:        req.Email,
		PasswordHash: string(hashedBytes),
	}

	// begin transaction database
	tx, err := service.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, customError.ErrInternalServer
	}

	// we should rollback if anything error or panic in the middle
	defer tx.Rollback()

	// store user to db with tx connection
	if err := service.userRepo.CreateTx(ctx, tx, user); err != nil {
		return nil, customError.ErrInternalServer
	}

	// create wallet
	wallet := &walletModel.Wallet{
		ID:       uuid.New().String(),
		UserID:   user.ID,
		Balance:  0.0,
		Currency: "INR",
		Status:   "active",
	}

	if err := service.walletRepo.CreateTx(ctx, tx, wallet); err != nil {
		return nil, customError.ErrInternalServer
	}

	if err := tx.Commit(); err != nil {
		return nil, customError.ErrInternalServer
	}

	return service.userRepo.FindByID(ctx, user.ID)
}

func (service *userService) UpdateProfile(ctx context.Context, id string, req userModel.UpdateUserRequest) (*userModel.User, error) {
	user, err := service.userRepo.FindByID(ctx, id)
	if err != nil {
		return nil, customError.NewAppError(
			http.StatusNotFound,
			"USER_NOT_FOUND",
			"User with given id not found",
		)
	}

	user.FullName = req.FullName

	if err := service.userRepo.Update(ctx, user); err != nil {
		return nil, customError.ErrInternalServer
	}

	return service.userRepo.FindByID(ctx, user.ID)
}

func (service *userService) GetProfile(ctx context.Context, id string) (*userModel.User, error) {
	user, err := service.userRepo.FindByID(ctx, id)

	if err != nil {
		return nil, customError.NewAppError(
			http.StatusNotFound,
			"USER_NOT_FOUND",
			"User with given id not found",
		)
	}

	return user, nil
}

func (service *userService) Login(ctx context.Context, req userModel.LoginRequest) (*userModel.LoginResponse, error) {
	// Find by email
	user, err := service.userRepo.FindByEmail(ctx, req.Email)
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

	return &userModel.LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

func (service *userService) SoftDelete(ctx context.Context, id string) error {
	if _, err := service.userRepo.FindByID(ctx, id); err != nil {
		return customError.NewAppError(
			http.StatusNotFound,
			"USER_NOT_FOUND",
			"User with given id not found",
		)
	}

	if err := service.userRepo.SoftDelete(ctx, id); err != nil {
		return customError.ErrInternalServer
	}

	return nil
}

func (service *userService) UpdateAvatar(ctx context.Context, id string, path string) error {
	user, err := service.userRepo.FindByID(ctx, id)

	if err != nil {
		return customError.NewAppError(
			http.StatusNotFound,
			"USER_NOT_FOUND",
			"User not found to update avatar",
		)
	}

	if err := service.userRepo.UpdateAvatar(ctx, user.ID, path); err != nil {
		return customError.ErrInternalServer
	}

	return nil
}