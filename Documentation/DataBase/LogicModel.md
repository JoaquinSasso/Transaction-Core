Logical Model of the Database

**User:**
- userId (UUID, PK)
- name
- nationality
- nationalId
- email
- phone
- address

**Account:**
- accountID (UUID, PK)
- userID (FK)
- currency
- balance
- status

**Transaction:**
- transactionID (UUID, PK)
- originAccountID (FK)
- destinationAccountID (FK)
- amount
- date
- type
- description

**Movement:**
- movementID (UUID, PK)
- accountID (FK)
- transactionID (FK)
- amount
