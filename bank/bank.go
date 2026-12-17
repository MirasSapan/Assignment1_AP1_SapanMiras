package bank

import (
	"errors"
	"math"
)

type Transaction struct {
	Kind         string
	Amount       float64
	BalanceAfter float64
}

type BankAccount struct {
	AccountNumber, HolderName string
	Balance                   float64
	Transactions              []Transaction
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
	a.Transactions = append(a.Transactions, Transaction{"Deposit", amount, a.Balance})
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
	a.Transactions = append(a.Transactions, Transaction{"Withdrawal", amount, a.Balance})
	return nil
}

func (a *BankAccount) GetBalance() float64 { return a.Balance }
