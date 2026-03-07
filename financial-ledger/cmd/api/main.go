package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	_ "github.com/lib/pq" // The underscore (_) is MANDATORY here
	"github.com/google/uuid"
	"github.com/joasasso/financial-ledger/internal/transfer/adapter"
	"github.com/joasasso/financial-ledger/internal/transfer/domain"
)

func main() {
	// 1. Database Connection
	connStr := "host=localhost port=5432 user=dev_user password=dev_password dbname=ledger_db sslmode=disable"
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// 2. Initialize the Adapter (Infrastructure)
	repo := adapter.NewPostgresRepository(db)

	// 3. Initialize the Service (Domain) with the Adapter
	transferService := domain.NewTransferService(repo, repo)

	fmt.Println("Financial Ledger Engine Started... 🚀")

	// 4. TEST: Let's try to simulate a transfer call
	// Note: In the next step, we will create an API to handle this via HTTP
	ctx := context.Background()
	originID := uuid.MustParse("paste-an-id-here-later")
	destID := uuid.MustParse("paste-another-id-here-later")
	
	err = transferService.ExecuteTransfer(ctx, originID, destID, 100.0, "unique-key-123")
	if err != nil {
		fmt.Printf("Transfer failed (expected if DB is empty): %v\n", err)
	}
}