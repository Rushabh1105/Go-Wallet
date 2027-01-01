package repository

import (
	"context"
	"database/sql"

	"github.com/Rushabh1105/Go-Wallet/monolith/internal/wallet/model"
	"github.com/stretchr/testify/mock"
)

type MockWalletRepository struct {
	mock.Mock
}

var _ WalletRepository = (*MockWalletRepository)(nil)

func (m *MockWalletRepository) CreateTx(ctx context.Context, tx *sql.Tx, wallet *model.Wallet) error {
	args := m.Called(ctx, tx, wallet)
	return args.Error(0)
}

func (m *MockWalletRepository) GetByUserId(ctx context.Context, userId string) (*model.Wallet, error) {
	args := m.Called(ctx, userId)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Wallet), args.Error(1)
}
func (m *MockWalletRepository) UpdateBalanceTx (ctx context.Context, tx *sql.Tx, walletID string, newBalance float64, currentVersion int) error {
	args := m.Called(ctx, tx, walletID, newBalance, currentVersion)
	return args.Error(0)
}