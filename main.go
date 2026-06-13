package main

import (
	"errors"
	"fmt"
)

type PaymentSystem struct {
	Users        map[string]*User
	Transactions []Transaction
}

func (p *PaymentSystem) AddUser(u *User) {
	p.Users[u.ID] = u
}

func (p *PaymentSystem) AddTransaction(t Transaction) {
	p.Transactions = append(p.Transactions, t)
}

type Transaction struct {
	FromID string
	ToID   string
	Amount float64
}

func (p *PaymentSystem) ProcessingTransactions(fromId string, toId string, amount float64) {
	if amount < 0 {
		fmt.Println("Введите положительную сумму!")
	}

	if userFrom, ok := p.Users[fromId]; !ok {
		fmt.Println("Нет такого отправителя, проверьте ID еще раз")
	} else if userTo, ok := p.Users[toId]; !ok {
		fmt.Println("Нет такого получателя, проверьте ID еще раз")
	} else {
		fmt.Println("Отправитель и получатель найдены, идет списание")
		if userFrom.Balance >= amount {
			userFrom.Withdraw(amount)
			userTo.Deposit(amount)
			fmt.Println("Списание у", userFrom.Name, "прошло успешно! Списание в размере:", amount, "Баланс:", userFrom.Balance)
			fmt.Println("Поступление на счет", userTo.Name, "прошло успешно! Воступление в размере:", amount, "Баланс:", userTo.Balance)
		} else {
			fmt.Println("У отправителя недостаточно средств, операция невозможна")
		}
		p.Users[fromId] = userFrom
		p.Users[toId] = userTo
	}
}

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

	paymentSystem := &PaymentSystem{
		Users:        make(map[string]*User),
		Transactions: make([]Transaction, 0),
	}
	paymentSystem.AddUser(user1)
	paymentSystem.AddUser(user2)

	paymentSystem.AddTransaction(Transaction{FromID: "one", ToID: "two", Amount: 200})
	paymentSystem.AddTransaction(Transaction{FromID: "two", ToID: "one", Amount: 2})
	paymentSystem.AddTransaction(Transaction{FromID: "one", ToID: "two", Amount: 20})

	for _, t := range paymentSystem.Transactions {
		paymentSystem.ProcessingTransactions(t.FromID, t.ToID, t.Amount)
	}

}
