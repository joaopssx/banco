package models

import "time"

type Account struct {
	Username          string
	Password          string
	Balance           float64
	History           []string
	DepositCount      int
	WithdrawCount     int
	BlockedUntil      time.Time
	IncorrectAttempts int
}
