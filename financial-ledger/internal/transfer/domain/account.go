package domain

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

// ErrInsufficientFunds is returned when an account balance is lower than the requested amount
var ErrInsufficientFunds = errors.New("insufficient funds in account")

// Account represents the primary financial entity in the system
type Account struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	Currency  string
	Balance   float64   // Note: In production, a Decimal type is preferred over float64
	Status    string    // ACTIVE, FROZEN, CLOSED
	Version   int       // Used for Optimistic Locking to prevent race conditions
	UpdatedAt time.Time
}

// CanWithdraw validates if the account has enough funds and is in a valid state
func (a *Account) CanWithdraw(amount float64) bool {
	return a.Balance >= amount && a.Status == "ACTIVE"
}