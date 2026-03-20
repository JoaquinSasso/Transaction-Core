package main

import (
	"database/sql"
	"fmt"
	"log"

	"github.com/labstack/echo/v4"
	_ "github.com/lib/pq"
	"github.com/joasasso/financial-ledger/internal/transfer/adapter"
	"github.com/joasasso/financial-ledger/internal/transfer/domain"
)

func main() {
	// 1. DB Connection (using your working 5433 port!)
	connStr := "postgres://dev_user:dev_password@localhost:5433/ledger_db?sslmode=disable"
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal(err)
	}

	// 2. Wiring
	repo := adapter.NewPostgresRepository(db)
	service := domain.NewTransferService(repo, repo)
	handler := &adapter.TransferHandler{Service: service}

	// 3. Web Server (Echo)
	e := echo.New()
	e.POST("/transfers", handler.HandleTransfer)

	fmt.Println("🚀 Financial Ledger API is live on http://localhost:8080")
	e.Logger.Fatal(e.Start(":8080"))
}