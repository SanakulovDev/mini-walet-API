package repository


import (
	"context"
	"mini-walet-API/internal/model"
)

type WalletRepository interface {
	Deposit(ctx context.Context, wallet *model.Wallet, amount float64) error
	Withdraw(ctx context.Context, wallet *model.Wallet, amount float64) error
}

