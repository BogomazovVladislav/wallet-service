package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"wallet-service/internal/application/wallet"
	"wallet-service/internal/infrastructure/config"
	"wallet-service/internal/infrastructure/db/postgres"
	routing "wallet-service/internal/infrastructure/http"
	httpHandlers "wallet-service/internal/infrastructure/http/handlers"
	"wallet-service/internal/infrastructure/repository"
)

func init() {
	if err := godotenv.Load("config.env"); err != nil {
		log.Print("No config.env file found")
	}
}

func main() {
	cfg := config.Load()

	db := postgres.Init(cfg.PostgresConfig)
	pool := db.Pool()

	walletRepo := repository.NewWalletRepository(pool)
	walletService := wallet.NewService(walletRepo)
	handlers := httpHandlers.New(walletService)

	mux := http.NewServeMux()
	routing.Init(mux, handlers)

	server := &http.Server{
		Addr:    ":" + cfg.AppConfig.Port,
		Handler: mux,
	}

	log.Printf("Сервер запущен http://%s:%s", cfg.AppConfig.Host, cfg.AppConfig.Port)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen error: %v\n", err)
		}
	}()

	<-ctx.Done()
	log.Println("Shutdown signal received")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("server shutdown failed: %v\n", err)
	}

	pool.Close()

	log.Println("Server exited properly")
}
