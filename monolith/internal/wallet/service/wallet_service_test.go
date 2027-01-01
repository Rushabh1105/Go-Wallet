package service

import (
	"context"
	"errors"
	"net/http"
	"testing"

	customError "github.com/Rushabh1105/Go-Wallet/monolith/internal/errors"
	walletModel "github.com/Rushabh1105/Go-Wallet/monolith/internal/wallet/model"
	walletRepo "github.com/Rushabh1105/Go-Wallet/monolith/internal/wallet/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetWalletByUserId_Success(t *testing.T) {
	mockRepo := new(walletRepo.MockWalletRepository)
	svc := NewWalletService(mockRepo)

	ctx := context.Background()
	expected := &walletModel.Wallet{
		ID:       "wallet-1",
		UserID:   "user-1",
		Balance:  250.50,
		Currency: "INR",
		Status:   "active",
	}

	mockRepo.On("GetByUserId", ctx, "user-1").Return(expected, nil).Once()

	wallet, err := svc.GetWalletByUserId(ctx, "user-1")

	require.NoError(t, err)
	assert.Equal(t, expected, wallet)
	mockRepo.AssertExpectations(t)
}

func TestGetWalletByUserId_NotFound(t *testing.T) {
	mockRepo := new(walletRepo.MockWalletRepository)
	svc := NewWalletService(mockRepo)

	ctx := context.Background()
	mockRepo.On("GetByUserId", ctx, "missing-user").Return(nil, errors.New("Wallet not found")).Once()

	wallet, err := svc.GetWalletByUserId(ctx, "missing-user")

	assert.Nil(t, wallet)
	var appErr *customError.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, http.StatusNotFound, appErr.StatusCode)
	assert.Equal(t, "WALLET_NOT_FOUND", appErr.Code)
	mockRepo.AssertExpectations(t)
}
