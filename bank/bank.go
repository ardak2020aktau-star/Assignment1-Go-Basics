package bank

import (
	"fmt"
)

// Transaction stores information about a bank operation.
type Transaction struct {
	Type         string
	Amount       float64
	BalanceAfter float64
}

// BankAccount represents a bank account.
type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	Transactions  []Transaction
}

// NewBankAccount creates a new bank account.
func NewBankAccount(number, holder string, balance float64) *BankAccount {
	return &BankAccount{
		AccountNumber: number,
		HolderName:    holder,
		Balance:       balance,
		Transactions:  []Transaction{},
	}
}

// Deposit adds money to the account.
func (b *BankAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("deposit amount must be greater than 0")
	}

	b.Balance += amount
	b.Transactions = append(b.Transactions, Transaction{
		Type:         "Deposit",
		Amount:       amount,
		BalanceAfter: b.Balance,
	})
	return nil
}

// Withdraw removes money from the account.
func (b *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("withdrawal amount must be greater than 0")
	}

	if amount > b.Balance {
		return fmt.Errorf("insufficient balance")
	}

	b.Balance -= amount
	b.Transactions = append(b.Transactions, Transaction{
		Type:         "Withdrawal",
		Amount:       amount,
		BalanceAfter: b.Balance,
	})
	return nil
}

// GetBalance returns the current account balance.
func (b *BankAccount) GetBalance() float64 {
	return b.Balance
}
