package service

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	customError "github.com/Rushabh1105/Go-Wallet/monolith/internal/errors"
	userModel "github.com/Rushabh1105/Go-Wallet/monolith/internal/user/model"
	userRepo "github.com/Rushabh1105/Go-Wallet/monolith/internal/user/repository"
	walletModel "github.com/Rushabh1105/Go-Wallet/monolith/internal/wallet/model"
	walletRepo "github.com/Rushabh1105/Go-Wallet/monolith/internal/wallet/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
)

func TestRegister_Success(t *testing.T) {
	mockUserRepo := new(userRepo.MockUserRepository)
	mockWalletRepo := new(walletRepo.MockWalletRepository)
	db, sqlMock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	svc := NewUserService(db, mockUserRepo, mockWalletRepo)
	ctx := context.Background()
	req := userModel.CreateUserRequest{
		FullName: "John Doe",
		Email:    "john.doe@example.com",
		Password: "password123",
	}

	expectedUser := &userModel.User{
		ID:       "user-1",
		FullName: req.FullName,
		Email:    req.Email,
	}

	mockUserRepo.On("FindByEmail", ctx, req.Email).Return(nil, errors.New("User not found")).Once()
	sqlMock.ExpectBegin()
	mockUserRepo.On("CreateTx", ctx, mock.AnythingOfType("*sql.Tx"), mock.MatchedBy(func(u *userModel.User) bool {
		return u.Email == req.Email && u.FullName == req.FullName && u.ID != "" && u.PasswordHash != req.Password
	})).Return(nil).Once()
	mockWalletRepo.On("CreateTx", ctx, mock.AnythingOfType("*sql.Tx"), mock.MatchedBy(func(w *walletModel.Wallet) bool {
		return w.ID != "" && w.UserID != "" && w.Currency == "INR" && w.Status == "active" && w.Balance == 0.0
	})).Return(nil).Once()
	sqlMock.ExpectCommit()
	mockUserRepo.On("FindByID", ctx, mock.AnythingOfType("string")).Return(expectedUser, nil).Once()

	user, err := svc.Register(ctx, req)

	require.NoError(t, err)
	assert.Equal(t, expectedUser, user)
	require.NoError(t, sqlMock.ExpectationsWereMet())
	mockUserRepo.AssertExpectations(t)
	mockWalletRepo.AssertExpectations(t)
}

func TestRegister_EmailAlreadyRegistered(t *testing.T) {
	mockUserRepo := new(userRepo.MockUserRepository)
	mockWalletRepo := new(walletRepo.MockWalletRepository)
	svc := NewUserService(nil, mockUserRepo, mockWalletRepo)

	ctx := context.Background()
	req := userModel.CreateUserRequest{
		FullName: "John Doe",
		Email:    "john.doe@example.com",
		Password: "password123",
	}

	mockUserRepo.On("FindByEmail", ctx, req.Email).Return(&userModel.User{ID: "existing-1", Email: req.Email}, nil).Once()

	user, err := svc.Register(ctx, req)

	assert.Nil(t, user)
	var appErr *customError.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, http.StatusConflict, appErr.StatusCode)
	assert.Equal(t, "EMAIL_ALREADY_REGISTERED", appErr.Code)
	mockUserRepo.AssertExpectations(t)
}

func TestRegister_CreateUserError(t *testing.T) {
	mockUserRepo := new(userRepo.MockUserRepository)
	mockWalletRepo := new(walletRepo.MockWalletRepository)
	db, sqlMock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	svc := NewUserService(db, mockUserRepo, mockWalletRepo)
	ctx := context.Background()
	req := userModel.CreateUserRequest{
		FullName: "John Doe",
		Email:    "john.doe@example.com",
		Password: "password123",
	}

	mockUserRepo.On("FindByEmail", ctx, req.Email).Return(nil, errors.New("User not found")).Once()
	sqlMock.ExpectBegin()
	mockUserRepo.On("CreateTx", ctx, mock.AnythingOfType("*sql.Tx"), mock.AnythingOfType("*model.User")).Return(errors.New("db error")).Once()
	sqlMock.ExpectRollback()

	user, err := svc.Register(ctx, req)

	assert.Nil(t, user)
	assert.ErrorIs(t, err, customError.ErrInternalServer)
	require.NoError(t, sqlMock.ExpectationsWereMet())
	mockUserRepo.AssertExpectations(t)
	mockWalletRepo.AssertNotCalled(t, "CreateTx", mock.Anything, mock.Anything, mock.Anything)
}

func TestRegister_CreateWalletError(t *testing.T) {
	mockUserRepo := new(userRepo.MockUserRepository)
	mockWalletRepo := new(walletRepo.MockWalletRepository)
	db, sqlMock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	svc := NewUserService(db, mockUserRepo, mockWalletRepo)
	ctx := context.Background()
	req := userModel.CreateUserRequest{
		FullName: "John Doe",
		Email:    "john.doe@example.com",
		Password: "password123",
	}

	mockUserRepo.On("FindByEmail", ctx, req.Email).Return(nil, errors.New("User not found")).Once()
	sqlMock.ExpectBegin()
	mockUserRepo.On("CreateTx", ctx, mock.AnythingOfType("*sql.Tx"), mock.AnythingOfType("*model.User")).Return(nil).Once()
	mockWalletRepo.On("CreateTx", ctx, mock.AnythingOfType("*sql.Tx"), mock.AnythingOfType("*model.Wallet")).Return(errors.New("wallet error")).Once()
	sqlMock.ExpectRollback()

	user, err := svc.Register(ctx, req)

	assert.Nil(t, user)
	assert.ErrorIs(t, err, customError.ErrInternalServer)
	require.NoError(t, sqlMock.ExpectationsWereMet())
	mockUserRepo.AssertExpectations(t)
	mockWalletRepo.AssertExpectations(t)
}

func TestGetProfile_Success(t *testing.T) {
	mockUserRepo := new(userRepo.MockUserRepository)
	mockWalletRepo := new(walletRepo.MockWalletRepository)
	svc := NewUserService(nil, mockUserRepo, mockWalletRepo)

	ctx := context.Background()
	expected := &userModel.User{ID: "user-1", FullName: "John Doe", Email: "john@example.com"}

	mockUserRepo.On("FindByID", ctx, "user-1").Return(expected, nil).Once()

	user, err := svc.GetProfile(ctx, "user-1")

	require.NoError(t, err)
	assert.Equal(t, expected, user)
	mockUserRepo.AssertExpectations(t)
}

func TestGetProfile_NotFound(t *testing.T) {
	mockUserRepo := new(userRepo.MockUserRepository)
	mockWalletRepo := new(walletRepo.MockWalletRepository)
	svc := NewUserService(nil, mockUserRepo, mockWalletRepo)

	ctx := context.Background()
	mockUserRepo.On("FindByID", ctx, "missing-id").Return(nil, errors.New("User not found")).Once()

	user, err := svc.GetProfile(ctx, "missing-id")

	assert.Nil(t, user)
	var appErr *customError.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, http.StatusNotFound, appErr.StatusCode)
	assert.Equal(t, "USER_NOT_FOUND", appErr.Code)
	mockUserRepo.AssertExpectations(t)
}

func TestUpdateProfile_Success(t *testing.T) {
	mockUserRepo := new(userRepo.MockUserRepository)
	mockWalletRepo := new(walletRepo.MockWalletRepository)
	svc := NewUserService(nil, mockUserRepo, mockWalletRepo)

	ctx := context.Background()
	existing := &userModel.User{ID: "user-1", FullName: "Old Name", Email: "john@example.com"}
	updated := &userModel.User{ID: "user-1", FullName: "New Name", Email: "john@example.com"}

	mockUserRepo.On("FindByID", ctx, "user-1").Return(existing, nil).Once()
	mockUserRepo.On("Update", ctx, mock.MatchedBy(func(u *userModel.User) bool {
		return u.ID == "user-1" && u.FullName == "New Name"
	})).Return(nil).Once()
	mockUserRepo.On("FindByID", ctx, "user-1").Return(updated, nil).Once()

	user, err := svc.UpdateProfile(ctx, "user-1", userModel.UpdateUserRequest{FullName: "New Name"})

	require.NoError(t, err)
	assert.Equal(t, "New Name", user.FullName)
	mockUserRepo.AssertExpectations(t)
}

func TestUpdateProfile_NotFound(t *testing.T) {
	mockUserRepo := new(userRepo.MockUserRepository)
	mockWalletRepo := new(walletRepo.MockWalletRepository)
	svc := NewUserService(nil, mockUserRepo, mockWalletRepo)

	ctx := context.Background()
	mockUserRepo.On("FindByID", ctx, "missing-id").Return(nil, errors.New("User not found")).Once()

	user, err := svc.UpdateProfile(ctx, "missing-id", userModel.UpdateUserRequest{FullName: "New Name"})

	assert.Nil(t, user)
	var appErr *customError.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, http.StatusNotFound, appErr.StatusCode)
	assert.Equal(t, "USER_NOT_FOUND", appErr.Code)
	mockUserRepo.AssertExpectations(t)
}

func TestUpdateProfile_UpdateError(t *testing.T) {
	mockUserRepo := new(userRepo.MockUserRepository)
	mockWalletRepo := new(walletRepo.MockWalletRepository)
	svc := NewUserService(nil, mockUserRepo, mockWalletRepo)

	ctx := context.Background()
	existing := &userModel.User{ID: "user-1", FullName: "Old Name", Email: "john@example.com"}

	mockUserRepo.On("FindByID", ctx, "user-1").Return(existing, nil).Once()
	mockUserRepo.On("Update", ctx, mock.AnythingOfType("*model.User")).Return(errors.New("db error")).Once()

	user, err := svc.UpdateProfile(ctx, "user-1", userModel.UpdateUserRequest{FullName: "New Name"})

	assert.Nil(t, user)
	assert.ErrorIs(t, err, customError.ErrInternalServer)
	mockUserRepo.AssertExpectations(t)
}

func TestLogin_Success(t *testing.T) {
	mockUserRepo := new(userRepo.MockUserRepository)
	mockWalletRepo := new(walletRepo.MockWalletRepository)
	svc := NewUserService(nil, mockUserRepo, mockWalletRepo)

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte("secret123"), bcrypt.MinCost)
	require.NoError(t, err)

	ctx := context.Background()
	user := &userModel.User{
		ID:           "user-1",
		Email:        "john@example.com",
		PasswordHash: string(hashedPassword),
	}

	mockUserRepo.On("FindByEmail", ctx, user.Email).Return(user, nil).Once()

	resp, err := svc.Login(ctx, userModel.LoginRequest{Email: user.Email, Password: "secret123"})

	require.NoError(t, err)
	assert.NotEmpty(t, resp.AccessToken)
	assert.NotEmpty(t, resp.RefreshToken)
	mockUserRepo.AssertExpectations(t)
}

func TestLogin_UserNotFound(t *testing.T) {
	mockUserRepo := new(userRepo.MockUserRepository)
	mockWalletRepo := new(walletRepo.MockWalletRepository)
	svc := NewUserService(nil, mockUserRepo, mockWalletRepo)

	ctx := context.Background()
	mockUserRepo.On("FindByEmail", ctx, "missing@example.com").Return(nil, errors.New("User not found")).Once()

	resp, err := svc.Login(ctx, userModel.LoginRequest{Email: "missing@example.com", Password: "secret123"})

	assert.Nil(t, resp)
	var appErr *customError.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, http.StatusUnauthorized, appErr.StatusCode)
	assert.Equal(t, "INVALID_CREDENTIALS", appErr.Code)
	mockUserRepo.AssertExpectations(t)
}

func TestLogin_WrongPassword(t *testing.T) {
	mockUserRepo := new(userRepo.MockUserRepository)
	mockWalletRepo := new(walletRepo.MockWalletRepository)
	svc := NewUserService(nil, mockUserRepo, mockWalletRepo)

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte("secret123"), bcrypt.MinCost)
	require.NoError(t, err)

	ctx := context.Background()
	user := &userModel.User{
		ID:           "user-1",
		Email:        "john@example.com",
		PasswordHash: string(hashedPassword),
	}

	mockUserRepo.On("FindByEmail", ctx, user.Email).Return(user, nil).Once()

	resp, err := svc.Login(ctx, userModel.LoginRequest{Email: user.Email, Password: "wrongpassword"})

	assert.Nil(t, resp)
	var appErr *customError.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, http.StatusUnauthorized, appErr.StatusCode)
	assert.Equal(t, "INVALID_CREDENTIALS", appErr.Code)
	mockUserRepo.AssertExpectations(t)
}

func TestSoftDelete_Success(t *testing.T) {
	mockUserRepo := new(userRepo.MockUserRepository)
	mockWalletRepo := new(walletRepo.MockWalletRepository)
	svc := NewUserService(nil, mockUserRepo, mockWalletRepo)

	ctx := context.Background()
	mockUserRepo.On("FindByID", ctx, "user-1").Return(&userModel.User{ID: "user-1"}, nil).Once()
	mockUserRepo.On("SoftDelete", ctx, "user-1").Return(nil).Once()

	err := svc.SoftDelete(ctx, "user-1")

	require.NoError(t, err)
	mockUserRepo.AssertExpectations(t)
}

func TestSoftDelete_NotFound(t *testing.T) {
	mockUserRepo := new(userRepo.MockUserRepository)
	mockWalletRepo := new(walletRepo.MockWalletRepository)
	svc := NewUserService(nil, mockUserRepo, mockWalletRepo)

	ctx := context.Background()
	mockUserRepo.On("FindByID", ctx, "missing-id").Return(nil, errors.New("User not found")).Once()

	err := svc.SoftDelete(ctx, "missing-id")

	var appErr *customError.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, http.StatusNotFound, appErr.StatusCode)
	assert.Equal(t, "USER_NOT_FOUND", appErr.Code)
	mockUserRepo.AssertExpectations(t)
	mockUserRepo.AssertNotCalled(t, "SoftDelete", mock.Anything, mock.Anything)
}

func TestSoftDelete_RepoError(t *testing.T) {
	mockUserRepo := new(userRepo.MockUserRepository)
	mockWalletRepo := new(walletRepo.MockWalletRepository)
	svc := NewUserService(nil, mockUserRepo, mockWalletRepo)

	ctx := context.Background()
	mockUserRepo.On("FindByID", ctx, "user-1").Return(&userModel.User{ID: "user-1"}, nil).Once()
	mockUserRepo.On("SoftDelete", ctx, "user-1").Return(errors.New("db error")).Once()

	err := svc.SoftDelete(ctx, "user-1")

	assert.ErrorIs(t, err, customError.ErrInternalServer)
	mockUserRepo.AssertExpectations(t)
}
