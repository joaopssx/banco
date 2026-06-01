package models

import "time"

type Transaction struct {
	Date        time.Time
	Description string
	Type        string
	Amount      float64
}

type Account struct {
	Username          string
	PasswordHash      string
	Balance           float64
	History           []Transaction
	DepositCount      int
	WithdrawCount     int
	BlockedUntil      time.Time
	IncorrectAttempts int
	BlockLevel        int
}
