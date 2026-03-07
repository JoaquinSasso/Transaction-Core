package main

import (
	"database/sql"
	"fmt"
	"log"
	_ "github.com/lib/pq"
	"github.com/google/uuid"
)

func main() {
	connStr := "postgres://dev_user:dev_password@localhost:5433/ledger_db?sslmode=disable"
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// 1. Create a Test User
	userID := uuid.New()
	_, err = db.Exec(`INSERT INTO users (user_id, full_name, national_id, email) 
		VALUES ($1, $2, $3, $4)`, userID, "Joaquin Sasso", "12345678", "joa@example.com")
	if err != nil { log.Fatal("Error seeding user: ", err) }

	// 2. Create Origin Account ($1000 balance)
	originID := uuid.New()
	_, err = db.Exec(`INSERT INTO accounts (account_id, user_id, currency, balance, status) 
		VALUES ($1, $2, $3, $4, $5)`, originID, userID, "ARS", 1000.00, "ACTIVE")
	
	// 3. Create Destination Account ($0 balance)
	destID := uuid.New()
	_, err = db.Exec(`INSERT INTO accounts (account_id, user_id, currency, balance, status) 
		VALUES ($1, $2, $3, $4, $5)`, destID, userID, "ARS", 0.00, "ACTIVE")

	fmt.Println("--- SEED DATA GENERATED ---")
	fmt.Printf("Origin Account ID: %s (Balance: $1000)\n", originID)
	fmt.Printf("Dest Account ID:   %s (Balance: $0)\n", destID)
	fmt.Println("---------------------------")
}