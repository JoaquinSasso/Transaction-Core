-- Extension for UUID generation
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Custom Types (Enums) for better data integrity
CREATE TYPE account_status AS ENUM ('ACTIVE', 'FROZEN', 'CLOSED');
CREATE TYPE transaction_type AS ENUM ('TRANSFER', 'DEPOSIT', 'WITHDRAWAL', 'REFUND');
CREATE TYPE transaction_status AS ENUM ('PENDING', 'COMPLETED', 'FAILED');

-- 1. Users Table
CREATE TABLE users (
    user_id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    full_name VARCHAR(255) NOT NULL,
    nationality VARCHAR(100),
    national_id VARCHAR(50) UNIQUE NOT NULL, -- DNI
    email VARCHAR(255) UNIQUE NOT NULL,
    phone VARCHAR(50),
    address TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- 2. Accounts Table
CREATE TABLE accounts (
    account_id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL REFERENCES users(user_id) ON DELETE RESTRICT,
    currency CHAR(3) NOT NULL DEFAULT 'ARS', -- ISO 4217
    balance NUMERIC(20, 4) NOT NULL DEFAULT 0.0000,
    status account_status DEFAULT 'ACTIVE',
    version INTEGER NOT NULL DEFAULT 1, -- For Optimistic Locking
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    
    CONSTRAINT positive_balance CHECK (balance >= 0) -- Business rule: no overdrafts
);

-- 3. Transactions Table (The Intent/Event)
CREATE TABLE transactions (
    transaction_id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    origin_account_id UUID REFERENCES accounts(account_id),
    destination_account_id UUID REFERENCES accounts(account_id),
    amount NUMERIC(20, 4) NOT NULL,
    transaction_date TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    type transaction_type NOT NULL,
    status transaction_status DEFAULT 'PENDING',
    description VARCHAR(255),
    idempotency_key VARCHAR(255) UNIQUE, -- Critical for avoiding double charges
    previous_hash TEXT, -- For Blockchain-style integrity
    current_hash TEXT,
    
    CONSTRAINT different_accounts CHECK (origin_account_id <> destination_account_id)
);

-- 4. Movements Table (The Ledger/Double-Entry)
CREATE TABLE movements (
    movement_id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    transaction_id UUID NOT NULL REFERENCES transactions(transaction_id) ON DELETE CASCADE,
    account_id UUID NOT NULL REFERENCES accounts(account_id),
    amount NUMERIC(20, 4) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Indices for performance
CREATE INDEX idx_accounts_user_id ON accounts(user_id);
CREATE INDEX idx_transactions_date ON transactions(transaction_date);
CREATE INDEX idx_movements_transaction_id ON movements(transaction_id);