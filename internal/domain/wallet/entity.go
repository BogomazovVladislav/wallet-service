package wallet

import (
	"time"

	"github.com/google/uuid"
)

type Wallet struct {
	id        uuid.UUID
	balance   int64
	createdAt time.Time
}

func New(id uuid.UUID, balance int64) *Wallet {
	return &Wallet{
		id:        id,
		balance:   balance,
		createdAt: time.Now(),
	}
}

func (w *Wallet) SetID(uuid uuid.UUID) {
	w.id = uuid
}
func (w *Wallet) SetBalance(balance int64) {
	w.balance = balance
}

func (w *Wallet) GetID() uuid.UUID {
	return w.id
}

func (w *Wallet) GetBalance() int64 {
	return w.balance
}
