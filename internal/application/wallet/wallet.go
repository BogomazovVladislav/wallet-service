package wallet

import (
	"context"

	"github.com/google/uuid"
	"wallet-service/internal/domain/wallet"
)

type Repository interface {
	UpdateBalance(ctx context.Context, walletID uuid.UUID, amount int64) error
	GetBalance(ctx context.Context, walletID uuid.UUID) (*wallet.Wallet, error)
}

type Service struct {
	walletRepository Repository
}

func NewService(walletRepository Repository) *Service {
	return &Service{
		walletRepository: walletRepository,
	}
}

func (s *Service) UpdateBalance(ctx context.Context, walletID uuid.UUID, amount int64) error {
	return s.walletRepository.UpdateBalance(ctx, walletID, amount)
}

func (s *Service) GetBalance(ctx context.Context, walletID uuid.UUID) (*wallet.Wallet, error) {
	return s.walletRepository.GetBalance(ctx, walletID)
}
