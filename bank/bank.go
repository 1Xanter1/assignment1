package bank

import (
	"errors"
	"fmt"
)

type transactions struct {
	Type   string
	Amount float64
}

type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	Transactions  []transactions
}

func (b *BankAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return errors.New("amount must be greater than zero")
	}
	b.Balance += amount
	b.Transactions = append(b.Transactions, transactions{Type: "deposit", Amount: amount})
	return nil
}
func (b *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return errors.New("amount must be greater than zero")
	}

	if b.Balance < amount {
		return errors.New("Insufficient balance")
	}

	b.Balance -= amount
	b.Transactions = append(b.Transactions, transactions{Type: "withdraw", Amount: amount})
	return nil
}

func (b *BankAccount) GetBalance() float64 {
	return b.Balance
}
func (b *BankAccount) ListTransactions() {
	if len(b.Transactions) == 0 {
		fmt.Println("No transactions found")
		return
	}
	for _, transaction := range b.Transactions {
		fmt.Println("%s: %.2f tenge\n", transaction.Type, transaction.Amount)
	}
}
