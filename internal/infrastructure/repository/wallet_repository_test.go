package repository

import (
	"context"
	"log"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/joho/godotenv"
	"github.com/stretchr/testify/require"
	"wallet-service/internal/infrastructure/config"
	"wallet-service/internal/infrastructure/db/postgres"
)

func init() {
	if err := godotenv.Load("../../../config.env"); err != nil {
		log.Print("No config.env file found")
	}
}

func TestRepository_UpdateBalance_Deposit(t *testing.T) {
	cfg := config.Load()
	db := postgres.Init(cfg.PostgresConfig)

	repo := NewWalletRepository(db.Pool())

	walletID := uuid.New()

	_, err := db.Pool().Exec(context.Background(),
		`INSERT INTO wallets (id, balance) VALUES ($1, 0)`,
		walletID,
	)
	require.NoError(t, err)

	err = repo.UpdateBalance(context.Background(), walletID, 100)
	require.NoError(t, err)

	wallet, err := repo.GetBalance(context.Background(), walletID)
	require.NoError(t, err)
	require.Equal(t, int64(100), wallet.GetBalance())
}

func TestRepository_UpdateBalance_Concurrent(t *testing.T) {
	cfg := config.Load()
	db := postgres.Init(cfg.PostgresConfig)
	repo := NewWalletRepository(db.Pool())

	walletID := uuid.New()
	_, err := db.Pool().Exec(context.Background(),
		`INSERT INTO wallets (id, balance) VALUES ($1, 0)`,
		walletID,
	)
	require.NoError(t, err)

	workers := 200
	wg := sync.WaitGroup{}
	errors := make(chan error, workers)

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			err := repo.UpdateBalance(context.Background(), walletID, 1)
			if err != nil {
				errors <- err
			}
		}()
	}

	wg.Wait()
	close(errors)

	successCount := int64(0)
	retryErrors := 0
	otherErrors := 0

	for err := range errors {
		if err.Error() == "retry limit exceeded" {
			retryErrors++
			t.Logf("Retry limit exceeded (нормально при экстремальной нагрузке): %v", err)
		} else {
			otherErrors++
			t.Logf("Неожиданная ошибка: %v", err)
		}
	}

	successCount = int64(workers) - int64(retryErrors) - int64(otherErrors)
	require.Equal(t, 0, otherErrors, "Не должно быть ошибок кроме retry limit exceeded")

	wallet, err := repo.GetBalance(context.Background(), walletID)
	require.NoError(t, err)
	require.Equal(t, successCount, wallet.GetBalance(),
		"Баланс должен равняться количеству успешных операций. Успешных: %d, Retry errors: %d, Всего: %d",
		successCount, retryErrors, workers)

	successRate := float64(successCount) / float64(workers)
	require.GreaterOrEqual(t, successRate, 0.5,
		"Должно быть успешно хотя бы 50%% операций при экстремальной нагрузке. Успешно: %.1f%% (%d/%d)",
		successRate*100, successCount, workers)

	t.Logf("Результат теста: успешно %d/%d операций (%.1f%%), retry errors: %d",
		successCount, workers, successRate*100, retryErrors)
}

func TestRepository_UpdateBalance_ConcurrentWithdraw(t *testing.T) {
	cfg := config.Load()
	db := postgres.Init(cfg.PostgresConfig)
	repo := NewWalletRepository(db.Pool())

	walletID := uuid.New()
	initialBalance := int64(1000)
	_, err := db.Pool().Exec(context.Background(),
		`INSERT INTO wallets (id, balance) VALUES ($1, $2)`,
		walletID, initialBalance,
	)
	require.NoError(t, err)

	workers := 200
	withdrawAmount := int64(1)
	wg := sync.WaitGroup{}
	errors := make(chan error, workers)
	successCount := int64(0)
	var mu sync.Mutex

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			err := repo.UpdateBalance(context.Background(), walletID, -withdrawAmount)
			if err != nil {
				errors <- err
			} else {
				mu.Lock()
				successCount++
				mu.Unlock()
			}
		}()
	}

	wg.Wait()
	close(errors)

	wallet, err := repo.GetBalance(context.Background(), walletID)
	require.NoError(t, err)

	require.GreaterOrEqual(t, wallet.GetBalance(), int64(0))

	expectedBalance := initialBalance - successCount*withdrawAmount
	require.Equal(t, expectedBalance, wallet.GetBalance())
}

func TestRepository_UpdateBalance_WalletNotFound(t *testing.T) {
	cfg := config.Load()
	db := postgres.Init(cfg.PostgresConfig)
	repo := NewWalletRepository(db.Pool())

	nonExistentWalletID := uuid.New()

	err := repo.UpdateBalance(context.Background(), nonExistentWalletID, 100)
	require.Error(t, err)
	require.Contains(t, err.Error(), "wallet not found")
}

func TestRepository_UpdateBalance_InsufficientFunds(t *testing.T) {
	cfg := config.Load()
	db := postgres.Init(cfg.PostgresConfig)
	repo := NewWalletRepository(db.Pool())

	walletID := uuid.New()
	_, err := db.Pool().Exec(context.Background(),
		`INSERT INTO wallets (id, balance) VALUES ($1, $2)`,
		walletID, 100,
	)
	require.NoError(t, err)

	err = repo.UpdateBalance(context.Background(), walletID, -200)
	require.Error(t, err)
	require.Contains(t, err.Error(), "insufficient funds")

	wallet, err := repo.GetBalance(context.Background(), walletID)
	require.NoError(t, err)
	require.Equal(t, int64(100), wallet.GetBalance())
}
