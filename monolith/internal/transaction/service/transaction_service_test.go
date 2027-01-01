package service

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	customError "github.com/Rushabh1105/Go-Wallet/monolith/internal/errors"
	ledgerModel "github.com/Rushabh1105/Go-Wallet/monolith/internal/ledger/model"
	ledgerRepo "github.com/Rushabh1105/Go-Wallet/monolith/internal/ledger/repository"
	"github.com/Rushabh1105/Go-Wallet/monolith/internal/transaction/model"
	txRepo "github.com/Rushabh1105/Go-Wallet/monolith/internal/transaction/repository"
	userModel "github.com/Rushabh1105/Go-Wallet/monolith/internal/user/model"
	userRepo "github.com/Rushabh1105/Go-Wallet/monolith/internal/user/repository"
	walletModel "github.com/Rushabh1105/Go-Wallet/monolith/internal/wallet/model"
	walletRepo "github.com/Rushabh1105/Go-Wallet/monolith/internal/wallet/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestTransfer_Success(t *testing.T) {
	mockTxRepo := new(txRepo.MockTransactionRepository)
	mockUserRepo := new(userRepo.MockUserRepository)
	mockWalletRepo := new(walletRepo.MockWalletRepository)
	mockLedgerRepo := new(ledgerRepo.MockLedgerRepository)

	db, sqlMock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	svc := NewTransactionService(db, mockTxRepo, mockUserRepo, mockWalletRepo, mockLedgerRepo)
	ctx := context.Background()
	req := model.TranferRequest{
		ReceiverEmail:  "receiver@example.com",
		Amount:         50,
		Description:    "dinner",
		IdempotencyKey: "idem-1",
	}

	receiver := &userModel.User{ID: "user-2", Email: req.ReceiverEmail}
	senderWallet := &walletModel.Wallet{ID: "wallet-1", UserID: "user-1", Balance: 100, Version: 1}
	receiverWallet := &walletModel.Wallet{ID: "wallet-2", UserID: "user-2", Balance: 25, Version: 2}

	mockTxRepo.On("GetByIdempotencyKey", ctx, req.IdempotencyKey).Return(nil, sql.ErrNoRows).Once()
	mockUserRepo.On("FindByEmail", ctx, req.ReceiverEmail).Return(receiver, nil).Once()
	sqlMock.ExpectBegin()
	mockWalletRepo.On("GetByUserId", ctx, "user-1").Return(senderWallet, nil).Once()
	mockWalletRepo.On("GetByUserId", ctx, "user-2").Return(receiverWallet, nil).Once()
	mockWalletRepo.On("UpdateBalanceTx", ctx, mock.AnythingOfType("*sql.Tx"), "wallet-1", 50.0, 1).Return(nil).Once()
	mockWalletRepo.On("UpdateBalanceTx", ctx, mock.AnythingOfType("*sql.Tx"), "wallet-2", 75.0, 2).Return(nil).Once()
	mockTxRepo.On("CreateTx", ctx, mock.AnythingOfType("*sql.Tx"), mock.MatchedBy(func(tx *model.Transaction) bool {
		return tx.Amount == 50 && tx.IdempotencyKey == "idem-1" && tx.Status == "success"
	})).Return(nil).Once()
	mockLedgerRepo.On("CreateTx", ctx, mock.AnythingOfType("*sql.Tx"), mock.MatchedBy(func(e *ledgerModel.LedgerEntry) bool {
		return e.WalletID == "wallet-1" && e.EntryType == "debit" && e.Amount == 50
	})).Return(nil).Once()
	mockLedgerRepo.On("CreateTx", ctx, mock.AnythingOfType("*sql.Tx"), mock.MatchedBy(func(e *ledgerModel.LedgerEntry) bool {
		return e.WalletID == "wallet-2" && e.EntryType == "credit" && e.Amount == 50
	})).Return(nil).Once()
	sqlMock.ExpectCommit()

	result, err := svc.Transfer(ctx, "user-1", req)

	require.NoError(t, err)
	assert.Equal(t, 50.0, result.Amount)
	assert.Equal(t, "success", result.Status)
	assert.Equal(t, "idem-1", result.IdempotencyKey)
	require.NoError(t, sqlMock.ExpectationsWereMet())
	mockTxRepo.AssertExpectations(t)
	mockUserRepo.AssertExpectations(t)
	mockWalletRepo.AssertExpectations(t)
	mockLedgerRepo.AssertExpectations(t)
}

func TestTransfer_IdempotencyReplay(t *testing.T) {
	mockTxRepo := new(txRepo.MockTransactionRepository)
	mockUserRepo := new(userRepo.MockUserRepository)
	mockWalletRepo := new(walletRepo.MockWalletRepository)
	mockLedgerRepo := new(ledgerRepo.MockLedgerRepository)

	svc := NewTransactionService(nil, mockTxRepo, mockUserRepo, mockWalletRepo, mockLedgerRepo)
	ctx := context.Background()
	existing := &model.Transaction{ID: "tx-1", IdempotencyKey: "idem-1", Amount: 50, Status: "success"}

	mockTxRepo.On("GetByIdempotencyKey", ctx, "idem-1").Return(existing, nil).Once()

	result, err := svc.Transfer(ctx, "user-1", model.TranferRequest{IdempotencyKey: "idem-1"})

	require.NoError(t, err)
	assert.Equal(t, existing, result)
	mockTxRepo.AssertExpectations(t)
}

func TestTransfer_IdempotencyDBError(t *testing.T) {
	mockTxRepo := new(txRepo.MockTransactionRepository)
	mockUserRepo := new(userRepo.MockUserRepository)
	mockWalletRepo := new(walletRepo.MockWalletRepository)
	mockLedgerRepo := new(ledgerRepo.MockLedgerRepository)

	svc := NewTransactionService(nil, mockTxRepo, mockUserRepo, mockWalletRepo, mockLedgerRepo)
	ctx := context.Background()

	mockTxRepo.On("GetByIdempotencyKey", ctx, "idem-1").Return(nil, errors.New("db error")).Once()

	result, err := svc.Transfer(ctx, "user-1", model.TranferRequest{IdempotencyKey: "idem-1"})

	assert.Nil(t, result)
	assert.ErrorIs(t, err, customError.ErrInternalServer)
	mockTxRepo.AssertExpectations(t)
}

func TestTransfer_ReceiverNotFound(t *testing.T) {
	mockTxRepo := new(txRepo.MockTransactionRepository)
	mockUserRepo := new(userRepo.MockUserRepository)
	mockWalletRepo := new(walletRepo.MockWalletRepository)
	mockLedgerRepo := new(ledgerRepo.MockLedgerRepository)

	svc := NewTransactionService(nil, mockTxRepo, mockUserRepo, mockWalletRepo, mockLedgerRepo)
	ctx := context.Background()

	mockTxRepo.On("GetByIdempotencyKey", ctx, "idem-1").Return(nil, sql.ErrNoRows).Once()
	mockUserRepo.On("FindByEmail", ctx, "missing@example.com").Return(nil, errors.New("User not found")).Once()

	result, err := svc.Transfer(ctx, "user-1", model.TranferRequest{
		ReceiverEmail:  "missing@example.com",
		IdempotencyKey: "idem-1",
	})

	assert.Nil(t, result)
	var appErr *customError.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, http.StatusNotFound, appErr.StatusCode)
	assert.Equal(t, "RECEIVER_NOT_FOUND", appErr.Code)
}

func TestTransfer_SameAccount(t *testing.T) {
	mockTxRepo := new(txRepo.MockTransactionRepository)
	mockUserRepo := new(userRepo.MockUserRepository)
	mockWalletRepo := new(walletRepo.MockWalletRepository)
	mockLedgerRepo := new(ledgerRepo.MockLedgerRepository)

	db, sqlMock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	svc := NewTransactionService(db, mockTxRepo, mockUserRepo, mockWalletRepo, mockLedgerRepo)
	ctx := context.Background()
	sameWallet := &walletModel.Wallet{ID: "wallet-1", UserID: "user-1", Balance: 100}

	mockTxRepo.On("GetByIdempotencyKey", ctx, "idem-1").Return(nil, sql.ErrNoRows).Once()
	mockUserRepo.On("FindByEmail", ctx, "self@example.com").Return(&userModel.User{ID: "user-1"}, nil).Once()
	sqlMock.ExpectBegin()
	mockWalletRepo.On("GetByUserId", ctx, "user-1").Return(sameWallet, nil).Twice()
	sqlMock.ExpectRollback()

	result, err := svc.Transfer(ctx, "user-1", model.TranferRequest{
		ReceiverEmail:  "self@example.com",
		Amount:         10,
		IdempotencyKey: "idem-1",
	})

	assert.Nil(t, result)
	var appErr *customError.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, http.StatusBadRequest, appErr.StatusCode)
	assert.Equal(t, "INVALID_TRANSFER", appErr.Code)
	require.NoError(t, sqlMock.ExpectationsWereMet())
}

func TestTransfer_InsufficientBalance(t *testing.T) {
	mockTxRepo := new(txRepo.MockTransactionRepository)
	mockUserRepo := new(userRepo.MockUserRepository)
	mockWalletRepo := new(walletRepo.MockWalletRepository)
	mockLedgerRepo := new(ledgerRepo.MockLedgerRepository)

	db, sqlMock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	svc := NewTransactionService(db, mockTxRepo, mockUserRepo, mockWalletRepo, mockLedgerRepo)
	ctx := context.Background()

	mockTxRepo.On("GetByIdempotencyKey", ctx, "idem-1").Return(nil, sql.ErrNoRows).Once()
	mockUserRepo.On("FindByEmail", ctx, "receiver@example.com").Return(&userModel.User{ID: "user-2"}, nil).Once()
	sqlMock.ExpectBegin()
	mockWalletRepo.On("GetByUserId", ctx, "user-1").Return(&walletModel.Wallet{ID: "wallet-1", Balance: 20}, nil).Once()
	mockWalletRepo.On("GetByUserId", ctx, "user-2").Return(&walletModel.Wallet{ID: "wallet-2", Balance: 50}, nil).Once()
	sqlMock.ExpectRollback()

	result, err := svc.Transfer(ctx, "user-1", model.TranferRequest{
		ReceiverEmail:  "receiver@example.com",
		Amount:         50,
		IdempotencyKey: "idem-1",
	})

	assert.Nil(t, result)
	var appErr *customError.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, http.StatusBadRequest, appErr.StatusCode)
	assert.Equal(t, "INSUFFICIENT_BALANCE", appErr.Code)
	require.NoError(t, sqlMock.ExpectationsWereMet())
}

func TestTransfer_ConcurrencyConflict(t *testing.T) {
	mockTxRepo := new(txRepo.MockTransactionRepository)
	mockUserRepo := new(userRepo.MockUserRepository)
	mockWalletRepo := new(walletRepo.MockWalletRepository)
	mockLedgerRepo := new(ledgerRepo.MockLedgerRepository)

	db, sqlMock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	svc := NewTransactionService(db, mockTxRepo, mockUserRepo, mockWalletRepo, mockLedgerRepo)
	ctx := context.Background()

	mockTxRepo.On("GetByIdempotencyKey", ctx, "idem-1").Return(nil, sql.ErrNoRows).Once()
	mockUserRepo.On("FindByEmail", ctx, "receiver@example.com").Return(&userModel.User{ID: "user-2"}, nil).Once()
	sqlMock.ExpectBegin()
	mockWalletRepo.On("GetByUserId", ctx, "user-1").Return(&walletModel.Wallet{ID: "wallet-1", Balance: 100, Version: 1}, nil).Once()
	mockWalletRepo.On("GetByUserId", ctx, "user-2").Return(&walletModel.Wallet{ID: "wallet-2", Balance: 50, Version: 1}, nil).Once()
	mockWalletRepo.On("UpdateBalanceTx", ctx, mock.AnythingOfType("*sql.Tx"), "wallet-1", 50.0, 1).Return(errors.New("Optimistic lock failed")).Once()
	sqlMock.ExpectRollback()

	result, err := svc.Transfer(ctx, "user-1", model.TranferRequest{
		ReceiverEmail:  "receiver@example.com",
		Amount:         50,
		IdempotencyKey: "idem-1",
	})

	assert.Nil(t, result)
	var appErr *customError.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, http.StatusConflict, appErr.StatusCode)
	assert.Equal(t, "CONCURRENCY_CONFLICT", appErr.Code)
	require.NoError(t, sqlMock.ExpectationsWereMet())
}

func TestGetHistory_Success(t *testing.T) {
	mockTxRepo := new(txRepo.MockTransactionRepository)
	mockUserRepo := new(userRepo.MockUserRepository)
	mockWalletRepo := new(walletRepo.MockWalletRepository)
	mockLedgerRepo := new(ledgerRepo.MockLedgerRepository)

	svc := NewTransactionService(nil, mockTxRepo, mockUserRepo, mockWalletRepo, mockLedgerRepo)
	ctx := context.Background()
	params := model.PaginationParams{Page: 1, Limit: 10}
	expectedTxs := []model.Transaction{{ID: "tx-1", Amount: 50}}

	mockWalletRepo.On("GetByUserId", ctx, "user-1").Return(&walletModel.Wallet{ID: "wallet-1"}, nil).Once()
	mockTxRepo.On("GetHistory", ctx, "wallet-1", params).Return(expectedTxs, int64(25), nil).Once()

	txs, meta, err := svc.GetHistory(ctx, "user-1", params)

	require.NoError(t, err)
	assert.Equal(t, expectedTxs, txs)
	assert.Equal(t, &model.PaginationMeta{Page: 1, Limit: 10, Total: 25, TotalPage: 3}, meta)
	mockWalletRepo.AssertExpectations(t)
	mockTxRepo.AssertExpectations(t)
}

func TestGetHistory_CapsLimitAt100(t *testing.T) {
	mockTxRepo := new(txRepo.MockTransactionRepository)
	mockUserRepo := new(userRepo.MockUserRepository)
	mockWalletRepo := new(walletRepo.MockWalletRepository)
	mockLedgerRepo := new(ledgerRepo.MockLedgerRepository)

	svc := NewTransactionService(nil, mockTxRepo, mockUserRepo, mockWalletRepo, mockLedgerRepo)
	ctx := context.Background()
	params := model.PaginationParams{Page: 1, Limit: 500}
	cappedParams := model.PaginationParams{Page: 1, Limit: 100}

	mockWalletRepo.On("GetByUserId", ctx, "user-1").Return(&walletModel.Wallet{ID: "wallet-1"}, nil).Once()
	mockTxRepo.On("GetHistory", ctx, "wallet-1", cappedParams).Return([]model.Transaction{}, int64(0), nil).Once()

	_, meta, err := svc.GetHistory(ctx, "user-1", params)

	require.NoError(t, err)
	assert.Equal(t, 100, meta.Limit)
	mockTxRepo.AssertExpectations(t)
}

func TestGetHistory_WalletNotFound(t *testing.T) {
	mockTxRepo := new(txRepo.MockTransactionRepository)
	mockUserRepo := new(userRepo.MockUserRepository)
	mockWalletRepo := new(walletRepo.MockWalletRepository)
	mockLedgerRepo := new(ledgerRepo.MockLedgerRepository)

	svc := NewTransactionService(nil, mockTxRepo, mockUserRepo, mockWalletRepo, mockLedgerRepo)
	ctx := context.Background()

	mockWalletRepo.On("GetByUserId", ctx, "missing-user").Return(nil, errors.New("Wallet not found")).Once()

	txs, meta, err := svc.GetHistory(ctx, "missing-user", model.PaginationParams{Page: 1, Limit: 10})

	assert.Nil(t, txs)
	assert.Nil(t, meta)
	var appErr *customError.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, http.StatusNotFound, appErr.StatusCode)
	assert.Equal(t, "WALLET_NOT_FOUND", appErr.Code)
}

func TestGetHistory_RepoError(t *testing.T) {
	mockTxRepo := new(txRepo.MockTransactionRepository)
	mockUserRepo := new(userRepo.MockUserRepository)
	mockWalletRepo := new(walletRepo.MockWalletRepository)
	mockLedgerRepo := new(ledgerRepo.MockLedgerRepository)

	svc := NewTransactionService(nil, mockTxRepo, mockUserRepo, mockWalletRepo, mockLedgerRepo)
	ctx := context.Background()
	params := model.PaginationParams{Page: 1, Limit: 10}

	mockWalletRepo.On("GetByUserId", ctx, "user-1").Return(&walletModel.Wallet{ID: "wallet-1"}, nil).Once()
	mockTxRepo.On("GetHistory", ctx, "wallet-1", params).Return(nil, int64(0), errors.New("db error")).Once()

	txs, meta, err := svc.GetHistory(ctx, "user-1", params)

	assert.Nil(t, txs)
	assert.Nil(t, meta)
	assert.ErrorIs(t, err, customError.ErrInternalServer)
}
