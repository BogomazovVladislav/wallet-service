package http

import (
	"net/http"

	"wallet-service/internal/infrastructure/http/handlers"
)

func Init(mux *http.ServeMux, h *handlers.Handlers) {
	api := http.NewServeMux()

	api.HandleFunc("POST /wallet", h.WalletHandler.UpdateBalance)
	api.HandleFunc("GET /wallets/{WALLET_UUID}", h.WalletHandler.GetBalance)

	mux.Handle("/api/v1/", http.StripPrefix("/api/v1", api))
}
