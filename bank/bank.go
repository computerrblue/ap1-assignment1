package bank

import (
	"errors"
	"math"
)

type Transaction struct {
	Type         string
	Amount       float64
	BalanceAfter float64
}

type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	transactions  []Transaction
}

func NewBankAccount(number, holder string) *BankAccount {
	return &BankAccount{AccountNumber: number, HolderName: holder}
}

func validAmount(amount float64) bool {
	return amount > 0 && !math.IsInf(amount, 0) && !math.IsNaN(amount)
}

func (a *BankAccount) Deposit(amount float64) error {
	if !validAmount(amount) {
		return errors.New("deposit amount must be greater than 0")
	}
	a.Balance += amount
	a.transactions = append(a.transactions, Transaction{"deposit", amount, a.Balance})
	return nil
}

func (a *BankAccount) Withdraw(amount float64) error {
	if !validAmount(amount) {
		return errors.New("withdrawal amount must be greater than 0")
	}
	if amount > a.Balance {
		return errors.New("insufficient funds")
	}
	a.Balance -= amount
	a.transactions = append(a.transactions, Transaction{"withdraw", amount, a.Balance})
	return nil
}

func (a *BankAccount) GetBalance() float64 {
	return a.Balance
}

func (a *BankAccount) Transactions() []Transaction {
	out := make([]Transaction, len(a.transactions))
	copy(out, a.transactions)
	return out
}
