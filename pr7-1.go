package main

import (
	"errors"
	"fmt"
)

type BankAccount struct {
	accountNumber string
	holderName    string
	balance       float64
}

func (b *BankAccount) Deposit(amount float64) {
	if amount <= 0 {
		fmt.Println("Сумма пополнения должна быть положительной")
		return
	}
	b.balance += amount
}

func (b *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return errors.New("сумма списания должна быть положительной")
	}
	if amount > b.balance {
		return errors.New("недостаточно средств на счёте")
	}
	b.balance -= amount
	return nil
}

func (b *BankAccount) GetBalance() float64 {
	return b.balance
}

func main() {
	acc := BankAccount{
		accountNumber: "19536781684243428",
		holderName:    "Степанов анатолий",
		balance:       9000,
	}

	acc.Deposit(800)
	fmt.Println("Баланс после пополнения:", acc.GetBalance())

	if err := acc.Withdraw(300); err != nil {
		fmt.Println("Ошибка:", err)
	} else {
		fmt.Println("Снято 300, баланс:", acc.GetBalance())
	}

	if err := acc.Withdraw(5000); err != nil {
		fmt.Println("Ошибка:", err)
	}
}
