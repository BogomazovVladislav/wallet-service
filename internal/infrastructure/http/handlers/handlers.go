package handlers

import "wallet-service/internal/application/wallet"

type Handlers struct {
	WalletHandler *WalletHandler
}

func New(
	walletService *wallet.Service,
) *Handlers {
	return &Handlers{
		WalletHandler: NewWalletHandler(walletService),
	}
}
