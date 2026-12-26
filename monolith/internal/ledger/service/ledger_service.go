package service

import (
	"context"

	"github.com/Rushabh1105/Go-Wallet/monolith/internal/ledger/model"
	ledgerRepository "github.com/Rushabh1105/Go-Wallet/monolith/internal/ledger/repository"
	userRepository "github.com/Rushabh1105/Go-Wallet/monolith/internal/user/repository"
	walletRepository "github.com/Rushabh1105/Go-Wallet/monolith/internal/wallet/repository"
)

type LedgerService interface {
	ReconcileWalletBalance(ctx context.Context, userId string) (bool, float64, float64, error)
	GetMutationHistory(ctx context.Context, userId string) ([]model.LedgerEntry, error)
}

type ledgerService struct {
	ledgerRepo ledgerRepository.LedgerRepository
	walletRepo walletRepository.WalletRepository
	userRepo   userRepository.UserRepository
}

func NewLedgerService(
	ledgerRepo ledgerRepository.LedgerRepository,
	walletRepo walletRepository.WalletRepository,
	userRepo userRepository.UserRepository,
) LedgerService {
	return &ledgerService{
		ledgerRepo: ledgerRepo,
		walletRepo: walletRepo,
		userRepo:   userRepo,
	}
}

func (service *ledgerService) ReconcileWalletBalance(ctx context.Context, userId string) (bool, float64, float64, error) {
	// Get user wallet
	wallet, err := service.walletRepo.GetByUserId(ctx, userId)
	if err != nil {
		return false, 0, 0, err
	}

	// Get the sum of all entries
	calculatedBalance, err := service.ledgerRepo.GetBalanceByWalletID(ctx, wallet.ID)
	if err != nil {
		return false, 0, 0, err
	}

	// Check if there is a discrepency
	isConsistent := wallet.Balance == calculatedBalance

	return isConsistent, wallet.Balance, calculatedBalance, nil
}

func (service *ledgerService) GetMutationHistory(ctx context.Context, userId string) ([]model.LedgerEntry, error) {
	wallet, err := service.walletRepo.GetByUserId(ctx, userId)

	if err != nil {
		return nil, err
	}
	return service.ledgerRepo.GetEntriesByWalletID(ctx, wallet.ID)
}
