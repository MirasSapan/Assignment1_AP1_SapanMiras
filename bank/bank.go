package bank

import (
	"errors"
	"fmt"
	"math"
)

type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	Transactions  []string
}

func validAmount(amount float64) bool {
	return amount > 0 && !math.IsInf(amount, 1)
}

func (a *BankAccount) Deposit(amount float64) error {
	if !validAmount(amount) {
		return errors.New("amount must be a positive finite number")
	}
	if math.IsInf(a.Balance+amount, 1) {
		return errors.New("balance would overflow")
	}
	a.Balance += amount
	line := fmt.Sprintf("Deposit %.2f | Balance: %.2f", amount, a.Balance)
	a.Transactions = append(a.Transactions, line)
	return nil
}

func (a *BankAccount) Withdraw(amount float64) error {
	if !validAmount(amount) {
		return errors.New("amount must be a positive finite number")
	}
	if amount > a.Balance {
		return errors.New("insufficient funds")
	}
	a.Balance -= amount
	line := fmt.Sprintf("Withdrawal %.2f | Balance: %.2f", amount, a.Balance)
	a.Transactions = append(a.Transactions, line)
	return nil
}

func (a *BankAccount) GetBalance() float64 {
	return a.Balance
}
