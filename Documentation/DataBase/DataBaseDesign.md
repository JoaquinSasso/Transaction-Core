# Technical Specification: High-Integrity Financial Ledger (Core Engine)

**Project Focus:** Atomic Transactions, Data Consistency, and Cryptographic Auditability.  

---

## 1. Executive Summary
This database model implements a **Double-Entry Bookkeeping** architecture. Unlike basic CRUD systems that simply update a "balance" column, this engine treats financial state as the immutable sum of all historical movements. This design is inspired by the architectures of **Stripe**, **Mercado Pago**, and **Modern Core Banking** systems.

## 2. Entity-Relationship Logic

### 2.1 Identity & Access (`users`)
* **Rationale:** Complete decoupling of legal identity from financial assets.
* **Seniority Feature:** Supports multi-account ownership. A single `user` can own multiple `accounts` in different currencies (ARS, USD, BTC) without data duplication.

### 2.2 The Source of Truth (`accounts`)
* **Decision: `NUMERIC(20, 4)` for balances.** 
   * *Reasoning:* Floating-point math (`float`, `double`) is strictly forbidden in finance due to binary rounding errors. We use arbitrary-precision decimals to ensure 100% accuracy.
* **Decision: Version-based Optimistic Locking.**
  * *Reasoning:* Prevents "Race Conditions." If two concurrent processes try to withdraw from the same account, the `version` increment ensures only one succeeds, forcing the other to retry with updated data.

### 2.3 The Business Intent (`transactions`)
* **Decision: `idempotency_key` (Unique Constraint).**
  * *Reasoning:* Essential for distributed systems. If a mobile client retries a request due to a timeout, the server uses this key to ensure the transaction is only processed **once**.
* **Decision: Cryptographic Chain (`previous_hash` & `current_hash`).**
  * *Reasoning:* Implements a **Tamper-Evident Ledger**. Each transaction is cryptographically linked to the previous one (SHA-256). Any manual alteration of historical data by a database admin would "break the chain," making the fraud instantly detectable.

### 2.4 The Atomic Movement (`movements`)
* **Decision: Append-Only Logic.**
  * *Reasoning:* Movements are **immutable**. We never `UPDATE` or `DELETE`. To fix an error, we issue a *Compensating Transaction*. This provides a perfect audit trail for regulators.

---

## 3. Database Schema (PostgreSQL DDL)

| Table | Primary Key | Key Relationships |
| :--- | :--- | :--- |
| `users` | UUID v4 | 1:N with `accounts` |
| `accounts` | UUID v4 | 1:N with `movements` |
| `transactions` | UUID v4 | 1:N with `movements` |
| `movements` | UUID v4 | Weak entity of `transactions` |

---

## 4. Integrity Constraints & Business Rules

1.  **Zero-Sum Rule:** Every `transaction_id` must have a corresponding set of `movements` whose sum is exactly **0.0000**.
2.  **Referential Integrity:** `ON DELETE RESTRICT` is applied to users and accounts to prevent the deletion of entities with active financial history.
3.  **Positive Balance Check:** A database-level `CHECK` constraint prevents balances from dropping below zero (unless an explicit overdraft limit is defined).

---

## 5. Future Scalability (Roadmap 2028)
* **Sharding Ready:** The use of `UUID` as Primary Keys allows the database to be partitioned across multiple servers without ID collisions.
* **Audit Ready:** The `metadata` (JSONB) column in transactions allows for storing IP addresses, Device IDs, and Geo-location without changing the schema, facilitating modern fraud detection.
* **Event Sourcing Compatibility:** The append-only nature of `movements` makes it easy to implement an event-sourced architecture in the future, if needed.