package model

type Wallet struct {
	ID int64 `json:"id"`
	Balance float64 `json:"balance"`
	
}

func (w *Wallet) Deposit(amount float64) {
	w.Balance += amount
}

func (w *Wallet) Withdraw(amount float64) {
	w.Balance -= amount
}

// DTO

type DepositRequest struct {
	Amount float64 `json:"amount"`
	UserID int64 `json:"user_id"`
}

type WithdrawRequest struct {
	Amount float64 `json:"amount"`
	UserID int64 `json:"user_id"`
}