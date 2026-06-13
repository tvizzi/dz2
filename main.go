package main

import (
	"errors"
	"fmt"
)

type User struct {
	ID      string
	Name    string
	Balance float64
}

func (u *User) Deposit(money float64) error {
	if money <= 0 {
		return errors.New("сумма должна быть положительной")
	}

	u.Balance += money
	return nil
}

func (u *User) Withdraw(money float64) error {
	if u.Balance >= money {
		u.Balance -= money
	} else {
		return errors.New("Ошибка, недостаточно средств")
	}

	return nil
}

func main() {
	user1 := &User{ID: "one", Name: "Олег", Balance: 450}
	user2 := &User{ID: "two", Name: "Серега", Balance: 0}

	fmt.Println("Баланс олега до пополнения:", user1.Balance)
	if err := user1.Deposit(400); err != nil {
		fmt.Println(err)
	}
	fmt.Println("Баланс олега после пополнения:", user1.Balance)

	fmt.Println("Баланс сереги до пополнения:", user2.Balance)
	if err := user2.Deposit(10); err != nil {
		fmt.Println(err)
	}
	fmt.Println("Баланс сереги после пополнения:", user2.Balance)

	fmt.Println("Баланс олега до снятия:", user1.Balance)
	if err := user1.Withdraw(500); err != nil {
		fmt.Println(err)
	}
	fmt.Println("Баланс олега после снятия:", user1.Balance)

	fmt.Println("Баланс сереги до снятия:", user2.Balance)
	if err := user2.Withdraw(50); err != nil {
		fmt.Println(err)
	}
	fmt.Println("Баланс сереги после снятия:", user2.Balance)
}
