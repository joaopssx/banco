package services

import (
	"banco/src/models"
	"fmt"
	"time"
)

func Deposit(account *models.Account, amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("valor invalido")
	}
	account.Balance += amount
	account.DepositCount++
	account.History = append(account.History, models.Transaction{
		Date:        time.Now(),
		Description: fmt.Sprintf("deposito: +r$ %.2f", amount),
		Type:        "deposit",
		Amount:      amount,
	})
	return nil
}

func Withdraw(account *models.Account, amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("valor invalido")
	}
	if amount > account.Balance {
		return fmt.Errorf("saldo insuficiente")
	}
	account.Balance -= amount
	account.WithdrawCount++
	account.History = append(account.History, models.Transaction{
		Date:        time.Now(),
		Description: fmt.Sprintf("saque: -r$ %.2f", amount),
		Type:        "withdraw",
		Amount:      amount,
	})
	return nil
}
