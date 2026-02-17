package postgres

import (
	"context"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
	"wallet-service/internal/infrastructure/config"
)

type DB struct {
	pool *pgxpool.Pool
}

func (db *DB) Pool() *pgxpool.Pool {
	return db.pool
}

func Init(cfg *config.PostgresSQL) *DB {
	connStr := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s",
		cfg.Host,
		cfg.Port,
		cfg.User,
		cfg.Password,
		cfg.DB,
	)

	config, err := pgxpool.ParseConfig(connStr)
	if err != nil {
		log.Fatal("Не удалось распарсить строку подключения:", err)
	}

	// СПЕЦИАЛЬНО НЕ УДАЛЯЛ
	// Настройка пула для высокой нагрузки (1000 RPS)
	// MaxConns - максимальное количество соединений в пуле
	// Для 1000 RPS нужно достаточно соединений, но не слишком много
	config.MaxConns = 100
	// MinConns - минимальное количество соединений, которые всегда открыты
	config.MinConns = 10
	// MaxConnLifetime - максимальное время жизни соединения
	config.MaxConnLifetime = 0 // без ограничения
	// MaxConnIdleTime - максимальное время простоя соединения
	config.MaxConnIdleTime = 0 // без ограничения
	// HealthCheckPeriod - период проверки здоровья соединений
	config.HealthCheckPeriod = 0 // использовать значение по умолчанию

	pool, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		log.Fatal("Не удалось подключиться к базе данных:", err)
	}

	if err := pool.Ping(context.Background()); err != nil {
		log.Fatal("Не удалось выполнить ping к базе данных:", err)
	}

	return &DB{pool: pool}
}
