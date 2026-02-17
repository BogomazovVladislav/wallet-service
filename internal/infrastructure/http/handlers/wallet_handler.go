package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
	"wallet-service/internal/application/wallet"
	"wallet-service/internal/infrastructure/dto"
)

type WalletHandler struct {
	service *wallet.Service
}

func NewWalletHandler(service *wallet.Service) *WalletHandler {
	return &WalletHandler{
		service: service,
	}
}

func (h *WalletHandler) UpdateBalance(w http.ResponseWriter, r *http.Request) {
	var req dto.WalletOperationRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	if req.Amount < 0 {
		http.Error(w, "amount must be positive", http.StatusBadRequest)
		return
	}

	walletID, err := uuid.Parse(req.WalletID)
	if err != nil {
		http.Error(w, "invalid uuid", http.StatusBadRequest)
		return
	}

	var amount int64

	switch req.OperationType {
	case dto.Deposit:
		amount = req.Amount
	case dto.Withdraw:
		amount = -req.Amount
	default:
		http.Error(w, "invalid operation type", http.StatusBadRequest)
		return
	}

	err = h.service.UpdateBalance(r.Context(), walletID, amount)
	if err != nil {
		errMsg := err.Error()
		switch errMsg {
		case "insufficient funds":
			http.Error(w, errMsg, http.StatusBadRequest)
			return
		case "wallet not found":
			http.Error(w, errMsg, http.StatusNotFound)
			return
		case "retry limit exceeded":
			http.Error(w, errMsg, http.StatusServiceUnavailable)
			return
		default:
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
	}

	w.WriteHeader(http.StatusOK)
}

func (h *WalletHandler) GetBalance(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("WALLET_UUID")
	walletID, err := uuid.Parse(id)
	if err != nil {
		http.Error(w, "invalid UUID", http.StatusBadRequest)
		return
	}

	balance, err := h.service.GetBalance(r.Context(), walletID)
	if err != nil {
		if err.Error() == "wallet not found" {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	response := dto.ToWalletResponse(balance)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	err = json.NewEncoder(w).Encode(response)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}
