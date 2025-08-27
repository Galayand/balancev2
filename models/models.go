// /models/models.go
package models

import "time"

type User struct {
	ID       int
	Username string
	Password string // This will be the hashed password
	Role     string // "admin" or "user"
}

type Account struct {
	ID             int
	UserID         int
	Name           string
	Currency       string
	Balance        float64
	DailyLimit     float64
	MonthlyLimit   float64
}

type Transaction struct {
	ID          int
	AccountID   int
	Type        string // "deposit", "withdrawal", "send", "receive"
	Amount      float64
	Note        string
	Timestamp   time.Time
}