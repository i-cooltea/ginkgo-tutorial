package test1

import "errors"

var ErrInsufficient = errors.New("余额不足")

type Account struct {
	Balance float64
}

func NewAccount() *Account {
	return &Account{Balance: 100}
}

func (a *Account) Deposit(amount float64) {
	a.Balance += amount
}

func (a *Account) Withdraw(amount float64) error {
	if amount > a.Balance {
		return ErrInsufficient
	}
	a.Balance -= amount
	return nil
}
