package dto

import "wallet-service/internal/domain/wallet"

type WalletResponse struct {
	ID      string `json:"id"`
	Balance int64  `json:"balance"`
}

func ToWalletResponse(w *wallet.Wallet) WalletResponse {
	return WalletResponse{
		ID:      w.GetID().String(),
		Balance: w.GetBalance(),
	}
}
