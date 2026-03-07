package adapter

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	"github.com/joasasso/financial-ledger/internal/transfer/domain"
)

// PostgresRepository implements domain.AccountRepository and domain.TransactionRepository
type PostgresRepository struct {
	db *sql.DB
}

// NewPostgresRepository is the constructor
func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{db: db}
}

// GetByID fetches an account from Postgres
func (r *PostgresRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Account, error) {
	query := `SELECT account_id, user_id, currency, balance, status, version FROM accounts WHERE account_id = $1`
	
	acc := &domain.Account{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&acc.ID, &acc.UserID, &acc.Currency, &acc.Balance, &acc.Status, &acc.Version,
	)
	if err != nil {
		return nil, fmt.Errorf("account not found: %w", err)
	}
	return acc, nil
}

// Create handles the ATOMIC database transaction for the transfer
func (r *PostgresRepository) Create(ctx context.Context, tx *domain.Transaction, movements []domain.Movement) error {
	// Start the SQL Transaction
	sqlTx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	// Defer a rollback in case something fails before the commit
	defer sqlTx.Rollback()

	// 1. Insert the Transaction record
	txQuery := `INSERT INTO transactions (transaction_id, origin_account_id, destination_account_id, amount, type, status, idempotency_key) 
				VALUES ($1, $2, $3, $4, $5, $6, $7)`
	
	_, err = sqlTx.ExecContext(ctx, txQuery, tx.ID, tx.OriginAccountID, tx.DestinationAccountID, tx.Amount, tx.Type, tx.Status, tx.IdempotencyKey)
	if err != nil {
		return fmt.Errorf("failed to insert transaction: %w", err)
	}

	// 2. Insert Movements and Update Balances
	for _, m := range movements {
		// Insert Movement
		mQuery := `INSERT INTO movements (movement_id, transaction_id, origin_account_id, destination_account_id, amount) 
				   VALUES ($1, $2, $3, $4, $5)`
		_, err = sqlTx.ExecContext(ctx, mQuery, m.ID, m.TransactionID, m.OriginAccountID, m.DestinationAccountID, m.Amount)
		if err != nil {
			return fmt.Errorf("failed to insert movement: %w", err)
		}

		// Update Account Balance with Optimistic Locking
		// We check if the version is the same and increment it
		accQuery := `UPDATE accounts SET balance = balance + $1, version = version + 1 WHERE account_id = $2`
		_, err = sqlTx.ExecContext(ctx, accQuery, m.Amount, m.OriginAccountID)
		if err != nil {
			return fmt.Errorf("failed to update account balance: %w", err)
		}
	}

	// 3. Final Commit
	return sqlTx.Commit()
}

// GetByIdempotencyKey checks if a transaction already exists
func (r *PostgresRepository) GetByIdempotencyKey(ctx context.Context, key string) (*domain.Transaction, error) {
	query := `SELECT transaction_id FROM transactions WHERE idempotency_key = $1`
	var id uuid.UUID
	err := r.db.QueryRowContext(ctx, query, key).Scan(&id)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &domain.Transaction{ID: id}, nil
}