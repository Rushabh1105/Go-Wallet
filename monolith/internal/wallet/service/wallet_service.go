package service

import (
	"context"
	"net/http"

	customError "github.com/Rushabh1105/Go-Wallet/monolith/internal/errors"
	"github.com/Rushabh1105/Go-Wallet/monolith/internal/wallet/model"
	"github.com/Rushabh1105/Go-Wallet/monolith/internal/wallet/repository"
)

type WalletService interface {
	GetWalletByUserId(ctx context.Context, userId string) (*model.Wallet, error)
}

type walletService struct {
	repo repository.WalletRepository
}

func NewWalletService(repo repository.WalletRepository) WalletService {
	return &walletService{repo: repo}
}

func (service *walletService) GetWalletByUserId(ctx context.Context, userId string) (*model.Wallet, error) {
	wallet, err := service.repo.GetByUserId(ctx, userId)

	if err != nil {
		return nil, customError.NewAppError(
			http.StatusNotFound,
			"WALLET_NOT_FOUND",
			"Wallet not found",
		)
	}
	return wallet, nil
}
