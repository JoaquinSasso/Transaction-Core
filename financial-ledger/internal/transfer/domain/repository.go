package domain

import (
	"context"
	"github.com/google/uuid"
)

// AccountRepository defines how we fetch account state
type AccountRepository interface {
	GetByID(ctx context.Context, id uuid.UUID) (*Account, error)
}

// TransactionRepository defines how we record the atomic financial event
type TransactionRepository interface {
	// Create must handle the SQL Transaction to ensure Atomicity
	Create(ctx context.Context, tx *Transaction, movements []Movement) error
	GetByIdempotencyKey(ctx context.Context, key string) (*Transaction, error)
}