package service

import (
	"context"
	"errors"
	"testing"

	ledgerModel "github.com/Rushabh1105/Go-Wallet/monolith/internal/ledger/model"
	ledgerRepo "github.com/Rushabh1105/Go-Wallet/monolith/internal/ledger/repository"
	userRepo "github.com/Rushabh1105/Go-Wallet/monolith/internal/user/repository"
	walletModel "github.com/Rushabh1105/Go-Wallet/monolith/internal/wallet/model"
	walletRepo "github.com/Rushabh1105/Go-Wallet/monolith/internal/wallet/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReconcileWalletBalance_Consistent(t *testing.T) {
	mockLedgerRepo := new(ledgerRepo.MockLedgerRepository)
	mockWalletRepo := new(walletRepo.MockWalletRepository)
	mockUserRepo := new(userRepo.MockUserRepository)
	svc := NewLedgerService(mockLedgerRepo, mockWalletRepo, mockUserRepo)

	ctx := context.Background()
	wallet := &walletModel.Wallet{ID: "wallet-1", UserID: "user-1", Balance: 150.00}

	mockWalletRepo.On("GetByUserId", ctx, "user-1").Return(wallet, nil).Once()
	mockLedgerRepo.On("GetBalanceByWalletID", ctx, "wallet-1").Return(150.00, nil).Once()

	consistent, walletBal, calcBal, err := svc.ReconcileWalletBalance(ctx, "user-1")

	require.NoError(t, err)
	assert.True(t, consistent)
	assert.Equal(t, 150.00, walletBal)
	assert.Equal(t, 150.00, calcBal)
	mockWalletRepo.AssertExpectations(t)
	mockLedgerRepo.AssertExpectations(t)
}

func TestReconcileWalletBalance_Discrepancy(t *testing.T) {
	mockLedgerRepo := new(ledgerRepo.MockLedgerRepository)
	mockWalletRepo := new(walletRepo.MockWalletRepository)
	mockUserRepo := new(userRepo.MockUserRepository)
	svc := NewLedgerService(mockLedgerRepo, mockWalletRepo, mockUserRepo)

	ctx := context.Background()
	wallet := &walletModel.Wallet{ID: "wallet-1", UserID: "user-1", Balance: 200.00}

	mockWalletRepo.On("GetByUserId", ctx, "user-1").Return(wallet, nil).Once()
	mockLedgerRepo.On("GetBalanceByWalletID", ctx, "wallet-1").Return(150.00, nil).Once()

	consistent, walletBal, calcBal, err := svc.ReconcileWalletBalance(ctx, "user-1")

	require.NoError(t, err)
	assert.False(t, consistent)
	assert.Equal(t, 200.00, walletBal)
	assert.Equal(t, 150.00, calcBal)
	mockWalletRepo.AssertExpectations(t)
	mockLedgerRepo.AssertExpectations(t)
}

func TestReconcileWalletBalance_WalletError(t *testing.T) {
	mockLedgerRepo := new(ledgerRepo.MockLedgerRepository)
	mockWalletRepo := new(walletRepo.MockWalletRepository)
	mockUserRepo := new(userRepo.MockUserRepository)
	svc := NewLedgerService(mockLedgerRepo, mockWalletRepo, mockUserRepo)

	ctx := context.Background()
	mockWalletRepo.On("GetByUserId", ctx, "user-1").Return(nil, errors.New("wallet not found")).Once()

	consistent, _, _, err := svc.ReconcileWalletBalance(ctx, "user-1")

	assert.Error(t, err)
	assert.False(t, consistent)
	mockWalletRepo.AssertExpectations(t)
}

func TestReconcileWalletBalance_LedgerError(t *testing.T) {
	mockLedgerRepo := new(ledgerRepo.MockLedgerRepository)
	mockWalletRepo := new(walletRepo.MockWalletRepository)
	mockUserRepo := new(userRepo.MockUserRepository)
	svc := NewLedgerService(mockLedgerRepo, mockWalletRepo, mockUserRepo)

	ctx := context.Background()
	wallet := &walletModel.Wallet{ID: "wallet-1", UserID: "user-1", Balance: 100.00}

	mockWalletRepo.On("GetByUserId", ctx, "user-1").Return(wallet, nil).Once()
	mockLedgerRepo.On("GetBalanceByWalletID", ctx, "wallet-1").Return(0.0, errors.New("db error")).Once()

	consistent, _, _, err := svc.ReconcileWalletBalance(ctx, "user-1")

	assert.Error(t, err)
	assert.False(t, consistent)
	mockWalletRepo.AssertExpectations(t)
	mockLedgerRepo.AssertExpectations(t)
}

func TestGetMutationHistory_Success(t *testing.T) {
	mockLedgerRepo := new(ledgerRepo.MockLedgerRepository)
	mockWalletRepo := new(walletRepo.MockWalletRepository)
	mockUserRepo := new(userRepo.MockUserRepository)
	svc := NewLedgerService(mockLedgerRepo, mockWalletRepo, mockUserRepo)

	ctx := context.Background()
	wallet := &walletModel.Wallet{ID: "wallet-1", UserID: "user-1"}
	expected := []ledgerModel.LedgerEntry{
		{ID: "entry-1", WalletID: "wallet-1", EntryType: "credit", Amount: 100},
	}

	mockWalletRepo.On("GetByUserId", ctx, "user-1").Return(wallet, nil).Once()
	mockLedgerRepo.On("GetEntriesByWalletID", ctx, "wallet-1").Return(expected, nil).Once()

	entries, err := svc.GetMutationHistory(ctx, "user-1")

	require.NoError(t, err)
	assert.Equal(t, expected, entries)
	mockWalletRepo.AssertExpectations(t)
	mockLedgerRepo.AssertExpectations(t)
}

func TestGetMutationHistory_WalletError(t *testing.T) {
	mockLedgerRepo := new(ledgerRepo.MockLedgerRepository)
	mockWalletRepo := new(walletRepo.MockWalletRepository)
	mockUserRepo := new(userRepo.MockUserRepository)
	svc := NewLedgerService(mockLedgerRepo, mockWalletRepo, mockUserRepo)

	ctx := context.Background()
	mockWalletRepo.On("GetByUserId", ctx, "user-1").Return(nil, errors.New("wallet not found")).Once()

	entries, err := svc.GetMutationHistory(ctx, "user-1")

	assert.Nil(t, entries)
	assert.Error(t, err)
	mockWalletRepo.AssertExpectations(t)
}

func TestGetMutationHistory_LedgerError(t *testing.T) {
	mockLedgerRepo := new(ledgerRepo.MockLedgerRepository)
	mockWalletRepo := new(walletRepo.MockWalletRepository)
	mockUserRepo := new(userRepo.MockUserRepository)
	svc := NewLedgerService(mockLedgerRepo, mockWalletRepo, mockUserRepo)

	ctx := context.Background()
	wallet := &walletModel.Wallet{ID: "wallet-1", UserID: "user-1"}

	mockWalletRepo.On("GetByUserId", ctx, "user-1").Return(wallet, nil).Once()
	mockLedgerRepo.On("GetEntriesByWalletID", ctx, "wallet-1").Return(nil, errors.New("db error")).Once()

	entries, err := svc.GetMutationHistory(ctx, "user-1")

	assert.Nil(t, entries)
	assert.Error(t, err)
	mockWalletRepo.AssertExpectations(t)
	mockLedgerRepo.AssertExpectations(t)
}
