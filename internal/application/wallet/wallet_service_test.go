package wallet

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"wallet-service/internal/domain/wallet"
)

type mockRepo struct {
	updateErr error
}

func (m *mockRepo) UpdateBalance(ctx context.Context, walletID uuid.UUID, amount int64) error {
	return m.updateErr
}

func (m *mockRepo) GetBalance(ctx context.Context, walletID uuid.UUID) (*wallet.Wallet, error) {
	return nil, nil
}

func TestService_Deposit_Success(t *testing.T) {
	repo := &mockRepo{}
	service := NewService(repo)

	err := service.UpdateBalance(context.Background(), uuid.New(), 100)

	require.NoError(t, err)
}

func TestService_Withdraw_InsufficientFunds(t *testing.T) {
	repo := &mockRepo{
		updateErr: errors.New("insufficient funds"),
	}
	service := NewService(repo)

	err := service.UpdateBalance(context.Background(), uuid.New(), -100)

	require.Error(t, err)
	require.Equal(t, "insufficient funds", err.Error())
}
